package provider

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/datarobot-community/terraform-provider-datarobot/internal/client"
	"github.com/hashicorp/go-retryablehttp"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

const (
	defaultTimeoutMinutes = 30

	faithfulnessOpenAiRuntimeParam      = "MODERATION_OOTB_RESPONSE_FAITHFULNESS_OPENAI_API_KEY"
	faithfulnessAzureOpenAiRuntimeParam = "MODERATION_OOTB_RESPONSE_FAITHFULNESS_AZURE_OPENAI_API_KEY"
	nemoAzureOpenAiRuntimeParam         = "MODERATION_NEMO_GUARDRAILS_PROMPT_AZURE_OPENAI_API_KEY"
)

type Knowable interface {
	IsUnknown() bool
	IsNull() bool
}

func IsKnown[T Knowable](t T) bool {
	return !t.IsUnknown() && !t.IsNull()
}

// retryGetRequests implements the retryable-http CheckRetry type.
func retryGetRequestsOnly(ctx context.Context, resp *http.Response, err error) (bool, error) {
	if resp != nil && resp.Request != nil && resp.Request.Method != http.MethodGet {
		// We don't want to blindly retry anything that isn't a GET method
		// because it's possible that a different method type mutated data on
		// the server even if the response wasn't successful. Application code
		// should handle any retries where appropriate.
		return false, nil
	}

	return retryablehttp.DefaultRetryPolicy(ctx, resp, err)
}

// leveledTFLogger implements the retryablehttp.LeveledLogger interface by adapting tflog methods.
type leveledTFLogger struct {
	baseCtx context.Context
}

func (l *leveledTFLogger) llArgsToTFLogArgs(keysAndValues []interface{}) map[string]interface{} {
	if argCount := len(keysAndValues); argCount%2 != 0 {
		tflog.Warn(l.baseCtx, fmt.Sprintf("unexpected number of log arguments: %d", argCount))
		return map[string]interface{}{}
	}
	additionalFields := make(map[string]interface{}, len(keysAndValues)/2)
	for i := 0; i < len(keysAndValues); i += 2 {
		value, ok := keysAndValues[i].(string)
		if !ok {
			continue
		}
		additionalFields[value] = keysAndValues[i+1]
	}
	return additionalFields
}

func (l *leveledTFLogger) Error(msg string, keysAndValues ...interface{}) {
	tflog.Error(l.baseCtx, msg, l.llArgsToTFLogArgs(keysAndValues))
}
func (l *leveledTFLogger) Info(msg string, keysAndValues ...interface{}) {
	tflog.Info(l.baseCtx, msg, l.llArgsToTFLogArgs(keysAndValues))
}
func (l *leveledTFLogger) Debug(msg string, keysAndValues ...interface{}) {
	tflog.Debug(l.baseCtx, msg, l.llArgsToTFLogArgs(keysAndValues))
}
func (l *leveledTFLogger) Warn(msg string, keysAndValues ...interface{}) {
	tflog.Warn(l.baseCtx, msg, l.llArgsToTFLogArgs(keysAndValues))
}

var _ retryablehttp.LeveledLogger = &leveledTFLogger{}

// traceAPICall is a helper for debugging which api calls are happening when to
// make it easier to determine for understanding what the provider framework is
// doing and for determining which calls will need to be mocked in our tests.
// Currently it relies on being manually called at each api call site which is
// unfortunate.
func traceAPICall(api string) {
	val, exists := os.LookupEnv("TRACE_API_CALLS")
	if exists && val == "1" {
		pc, _, _, _ := runtime.Caller(1)
		fmt.Fprintf(os.Stderr, "DataRobot API Call: %s (%s)\n", api, runtime.FuncForPC(pc).Name())
	}
}

// HookGlobal sets `*ptr = val` and returns a closure for restoring `*ptr` to
// its original value. A runtime panic will occur if `val` is not assignable to
// `*ptr`.
func HookGlobal[T any](ptr *T, val T) func() {
	orig := *ptr
	*ptr = val
	return func() { *ptr = orig }
}

func contains[T any](s []T, value T) bool {
	for _, v := range s {
		if reflect.DeepEqual(v, value) {
			return true
		}
	}
	return false
}

// isAnyFeatureFlagEnabled reports whether at least one of flagNames is enabled. It
// stops at the first enabled flag, so callers that list the most common flag first
// pay a single API call. It reports true when the server does not serve the
// entitlements API (404), as on the Agent Runtime Grid: the flags can't be checked
// there, so the API that needs them decides.
func isAnyFeatureFlagEnabled(ctx context.Context, service client.Service, flagNames []string) (bool, error) {
	for _, flagName := range flagNames {
		enabled, err := service.IsFeatureFlagEnabled(ctx, flagName)
		if errors.Is(err, &client.NotFoundError{}) {
			return true, nil
		}
		if err != nil {
			return false, err
		}
		if enabled {
			return true, nil
		}
	}

	return false, nil
}

func setStringValueIfKnown(target *string, source basetypes.StringValue) {
	if IsKnown(source) {
		*target = source.ValueString()
	}
}

// debugEnabled reports whether a DATAROBOT_DEBUG-style value turns debug mode on.
// Unset and the usual falsey spellings are off; any other non-empty value is on.
func debugEnabled(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", "0", "false", "off", "no":
		return false
	default:
		return true
	}
}

func getExponentialBackoff() backoff.BackOff {
	expBackoff := backoff.NewExponentialBackOff()
	expBackoff.InitialInterval = 1 * time.Second
	expBackoff.MaxInterval = 10 * time.Second

	timeout, err := strconv.Atoi(os.Getenv(TimeoutMinutesEnvVar))
	if err != nil || timeout <= 0 {
		timeout = defaultTimeoutMinutes
	}
	expBackoff.MaxElapsedTime = time.Duration(timeout) * time.Minute

	return expBackoff
}

type TaskFailedError struct {
	Message string
}

func (e *TaskFailedError) Error() string {
	return e.Message
}

func waitForGenAITaskStatusToComplete(ctx context.Context, s client.Service, id string) error {
	return waitForTaskStatusToCompleteGeneric(ctx, s, id, true, true)
}

func waitForTaskStatusToComplete(ctx context.Context, s client.Service, id string) error {
	return waitForTaskStatusToCompleteGeneric(ctx, s, id, false, true)
}

func waitForModelReplacementTaskToComplete(ctx context.Context, s client.Service, id string) error {
	return waitForTaskStatusToCompleteGeneric(ctx, s, id, false, false)
}

func waitForTaskStatusToCompleteGeneric(ctx context.Context, s client.Service, id string, isGenAI bool, proceedOnStuckInitialized bool) error {
	expBackoff := getExponentialBackoff()

	startTime := time.Now()

	operation := func() error {
		var task *client.TaskStatusResponse
		var err error
		if isGenAI {
			traceAPICall("GetGenAITaskStatus")
			task, err = s.GetGenAITaskStatus(ctx, id)
		} else {
			traceAPICall("GetTaskStatus")
			task, err = s.GetTaskStatus(ctx, id)
		}

		if err != nil {
			if err.Error() == "request was redirected" { // the task was completed, so the request got redirected
				return nil
			}
			return backoff.Permanent(err)
		}

		switch task.Status {
		case "ERROR", "ABORTED", "EXPIRED":
			message := task.Message
			if message == "" {
				message = fmt.Sprintf("task %s ended in terminal status %s", id, task.Status)
			}
			return backoff.Permanent(&TaskFailedError{Message: message})
		case "COMPLETED":
			return nil
		}

		elapsed := time.Since(startTime).Round(time.Second)

		// If the task has been stuck in INITIALIZED for over 2 minutes,
		// the status endpoint is likely not updating — proceed so the caller
		// can check the resource directly.
		if proceedOnStuckInitialized && task.Status == "INITIALIZED" && elapsed > 2*time.Minute {
			tflog.Warn(ctx, "Task stuck in INITIALIZED, proceeding to check resource directly", map[string]interface{}{
				"task_id": id,
				"elapsed": elapsed.String(),
			})
			return nil
		}

		tflog.Info(ctx, "Waiting for task to complete", map[string]interface{}{
			"task_id":        id,
			"current_status": task.Status,
			"elapsed":        elapsed.String(),
		})
		return fmt.Errorf("task %s is not completed (current status: %s, elapsed: %s)", id, task.Status, elapsed)
	}

	// Retry the operation using the backoff strategy
	return backoff.Retry(operation, expBackoff)
}

func waitForDatasetToBeReady(ctx context.Context, service client.Service, datasetId string) (*client.Dataset, error) {
	expBackoff := getExponentialBackoff()

	operation := func() error {
		traceAPICall("GetDataset")
		dataset, err := service.GetDataset(ctx, datasetId)
		if err != nil {
			return backoff.Permanent(err)
		}
		if dataset.ProcessingState == "ERROR" {
			return backoff.Permanent(errors.New(*dataset.Error))
		}
		if dataset.ProcessingState != "COMPLETED" {
			return errors.New("dataset is not ready")
		}

		return nil
	}

	// Retry the operation using the backoff strategy
	err := backoff.Retry(operation, expBackoff)
	if err != nil {
		return nil, err
	}

	traceAPICall("GetDataset")
	return service.GetDataset(ctx, datasetId)
}

func waitForApplicationToBeReady(ctx context.Context, service client.Service, id string) (*client.Application, error) {
	expBackoff := getExponentialBackoff()

	operation := func() error {
		traceAPICall("GetCustomApplication")
		customApplication, err := service.GetApplication(ctx, id)
		if err != nil {
			return backoff.Permanent(err)
		}
		if customApplication.Status == "failed" {
			return backoff.Permanent(errors.New("application failed to create, review the logs for more details"))
		}

		if customApplication.Status != "running" {
			return errors.New("application is not ready")
		}

		return nil
	}

	// Retry the operation using the backoff strategy
	err := backoff.Retry(operation, expBackoff)
	if err != nil {
		return nil, err
	}

	traceAPICall("GetCustomApplication")
	return service.GetApplication(ctx, id)
}

func waitForRegisteredModelVersionToBeReady(ctx context.Context, service client.Service, registeredModelId string, versionId string) error {
	expBackoff := getExponentialBackoff()

	operation := func() error {
		ready, err := service.IsRegisteredModelVersionReady(ctx, registeredModelId, versionId)
		if err != nil {
			return backoff.Permanent(err)
		}
		if !ready {
			return errors.New("registered model version is not ready")
		}
		return nil
	}

	// Retry the operation using the backoff strategy
	err := backoff.Retry(operation, expBackoff)
	if err != nil {
		return err
	}
	return nil
}

func checkCredentialNameAlreadyExists(err error, name string) string {
	return checkNameAlreadyExists(err, name, "Credential")
}

func checkApplicationNameAlreadyExists(err error, name string) string {
	return checkNameAlreadyExists(err, name, "Application")
}

// deleteApplicationAfterFailedCreate deletes an application whose create failed after the
// platform had already made it. Terraform saves no state for a failed create, so the application
// would otherwise stay on the platform with nothing tracking it. A failed delete becomes a
// warning that names the application.
func deleteApplicationAfterFailedCreate(ctx context.Context, service client.Service, id string, diags *diag.Diagnostics) {
	traceAPICall("DeleteCustomApplication")
	if err := service.DeleteApplication(ctx, id); err != nil {
		diags.AddWarning(
			"Custom Application left behind",
			fmt.Sprintf("Custom Application %s was created, and deleting it after the failure did not work: %s. Delete it manually.", id, err),
		)
	}
}

func checkNameAlreadyExists(err error, name string, resourceType string) string {
	errMessage := err.Error()
	if strings.Contains(errMessage, "already in use") ||
		strings.Contains(errMessage, "already exist") ||
		strings.Contains(errMessage, "is already used") {
		errMessage = fmt.Sprintf("%s name must be unique, and name '%s' is already in use", resourceType, name)
	}

	return errMessage
}

func isNewRuntimeParametersAttrNotSupportedError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "runtimeParameters is not allowed key") ||
		strings.Contains(msg, "requires the RUNTIME_PARAMETERS_IMPROVEMENTS feature to be enabled")
}

// buildV1RuntimeParamPayload builds the JSON payload for a v1 runtime
// parameter update. It includes all params from planVals and nil entries for
// any params present in stateVals but absent from planVals, so the API clears
// removed params. Returns an empty string when there is nothing to send.
func buildV1RuntimeParamPayload(ctx context.Context, stateVals, planVals types.List) (string, error) {
	planParams := make([]RuntimeParameterValue, 0)
	if IsKnown(planVals) {
		if diags := planVals.ElementsAs(ctx, &planParams, false); diags.HasError() {
			return "", fmt.Errorf("reading plan runtime parameter values: %s", diags.Errors()[0].Detail())
		}
	}

	stateParams := make([]RuntimeParameterValue, 0)
	if IsKnown(stateVals) {
		if diags := stateVals.ElementsAs(ctx, &stateParams, false); diags.HasError() {
			return "", fmt.Errorf("reading state runtime parameter values: %s", diags.Errors()[0].Detail())
		}
	}

	planKeys := make(map[string]bool, len(planParams))
	for _, p := range planParams {
		planKeys[p.Key.ValueString()] = true
	}

	params := make([]client.RuntimeParameterValueRequest, 0, len(planParams)+len(stateParams))
	for _, p := range planParams {
		value, err := formatRuntimeParameterValue(p.Type.ValueString(), p.Value.ValueString())
		if err != nil {
			return "", err
		}
		params = append(params, client.RuntimeParameterValueRequest{
			FieldName: p.Key.ValueString(),
			Type:      p.Type.ValueString(),
			Value:     &value,
		})
	}
	for _, sp := range stateParams {
		if !planKeys[sp.Key.ValueString()] {
			params = append(params, client.RuntimeParameterValueRequest{
				FieldName: sp.Key.ValueString(),
				Type:      sp.Type.ValueString(),
				Value:     nil,
			})
		}
	}

	if len(params) == 0 {
		return "", nil
	}

	jsonParams, err := json.Marshal(params)
	if err != nil {
		return "", err
	}
	return string(jsonParams), nil
}

func formatRuntimeParameterValues(
	ctx context.Context,
	runtimeParameterValues []client.RuntimeParameter,
	parametersInPlan basetypes.ListValue,
) (
	basetypes.ListValue,
	diag.Diagnostics,
) {
	return formatRuntimeParameterValuesInternal(ctx, runtimeParameterValues, parametersInPlan, false)
}

func formatRuntimeParameterValuesInternal(
	ctx context.Context,
	runtimeParameterValues []client.RuntimeParameter,
	parametersInPlan basetypes.ListValue,
	isRetrainingJob bool,
) (
	basetypes.ListValue,
	diag.Diagnostics,
) {
	// copy parameters in stable order
	parameters := make([]RuntimeParameterValue, 0)

	if IsKnown(parametersInPlan) {
		if diags := parametersInPlan.ElementsAs(ctx, &parameters, false); diags.HasError() {
			return basetypes.ListValue{}, diags
		}
	}

	sort.SliceStable(runtimeParameterValues, func(i, j int) bool {
		return runtimeParameterValues[i].FieldName < runtimeParameterValues[j].FieldName
	})
	for _, param := range runtimeParameterValues {
		// skip the parameter if it already exists in the plan
		found := false
		for _, p := range parameters {
			if p.Key == types.StringValue(param.FieldName) {
				found = true
				break
			}
		}
		if found {
			continue
		}

		if isManagedByGuards(param) {
			// skip the parameter if it is managed by guards
			continue
		}

		if isRetrainingJob && isManagedByRetrainingPolicy(param) {
			// skip the parameter if it is managed by retraining policy
			continue
		}

		var defaultValue = param.DefaultValue
		if param.DefaultValue == nil {
			switch param.Type {
			case "numeric":
				defaultValue = 0.0
			case "boolean":
				defaultValue = false
			}
		}

		// Skip if current value equals default value or if current value is nil
		if param.CurrentValue == nil || param.CurrentValue == defaultValue {
			continue
		}

		parameter := RuntimeParameterValue{
			Key:   types.StringValue(param.FieldName),
			Type:  types.StringValue(param.Type),
			Value: types.StringValue(fmt.Sprintf("%v", param.CurrentValue)),
		}

		parameters = append(parameters, parameter)
	}

	return listValueFromRuntimParameters(ctx, parameters)
}

// formatRuntimeParameterValuesByManagedKeys returns only the parameters
// declared in parametersInPlan, refreshed with current values from the API
// response. Undeclared metadata-injected params are excluded to prevent drift.
func formatRuntimeParameterValuesByManagedKeys(
	ctx context.Context,
	apiParams []client.RuntimeParameter,
	parametersInPlan basetypes.ListValue,
) (basetypes.ListValue, diag.Diagnostics) {
	if parametersInPlan.IsNull() {
		return parametersInPlan, nil
	}

	declared := make([]RuntimeParameterValue, 0)
	if IsKnown(parametersInPlan) {
		if diags := parametersInPlan.ElementsAs(ctx, &declared, false); diags.HasError() {
			return basetypes.ListValue{}, diags
		}
	}

	// Build lookup of API current values by key.
	apiByKey := make(map[string]client.RuntimeParameter, len(apiParams))
	for _, p := range apiParams {
		apiByKey[p.FieldName] = p
	}

	// Walk declared params in their original order, refreshing values from the
	// API response so that drift is detected on the next plan.
	result := make([]RuntimeParameterValue, 0, len(declared))
	for _, d := range declared {
		key := d.Key.ValueString()
		if apiParam, ok := apiByKey[key]; ok && apiParam.CurrentValue != nil {
			result = append(result, RuntimeParameterValue{
				Key:   d.Key,
				Type:  d.Type,
				Value: types.StringValue(fmt.Sprintf("%v", apiParam.CurrentValue)),
			})
		} else {
			// Key not yet visible from the API (e.g. pending version) — keep
			// the plan value to avoid a spurious diff.
			result = append(result, d)
		}
	}

	return listValueFromRuntimParameters(ctx, result)
}

// mergeBlueprintRuntimeParameters restores blueprint-set runtime params the
// plan doesn't declare. Plan values win on conflict; keys dropped from state
// to plan stay dropped.
func mergeBlueprintRuntimeParameters(
	ctx context.Context,
	apiParams []client.RuntimeParameter,
	stateVals, planVals basetypes.ListValue,
) (basetypes.ListValue, diag.Diagnostics) {
	declared := make([]RuntimeParameterValue, 0)
	if IsKnown(planVals) {
		if diags := planVals.ElementsAs(ctx, &declared, false); diags.HasError() {
			return basetypes.ListValue{}, diags
		}
	}
	declaredKeys := make(map[string]bool, len(declared))
	for _, d := range declared {
		declaredKeys[d.Key.ValueString()] = true
	}

	stateEntries := make([]RuntimeParameterValue, 0)
	if IsKnown(stateVals) {
		if diags := stateVals.ElementsAs(ctx, &stateEntries, false); diags.HasError() {
			return basetypes.ListValue{}, diags
		}
	}
	stateKeys := make(map[string]bool, len(stateEntries))
	for _, s := range stateEntries {
		stateKeys[s.Key.ValueString()] = true
	}

	carryover := make([]RuntimeParameterValue, 0, len(apiParams))
	for _, param := range apiParams {
		key := param.FieldName
		if declaredKeys[key] {
			continue
		}
		if stateKeys[key] {
			continue
		}

		if param.OverrideValue == nil {
			continue
		}

		carryover = append(carryover, RuntimeParameterValue{
			Key:   types.StringValue(key),
			Type:  types.StringValue(param.Type),
			Value: types.StringValue(fmt.Sprintf("%v", param.CurrentValue)),
		})
	}

	merged := make([]RuntimeParameterValue, 0, len(carryover)+len(declared))
	merged = append(merged, carryover...)
	merged = append(merged, declared...)
	return listValueFromRuntimParameters(ctx, merged)
}

func isManagedByGuards(param client.RuntimeParameter) bool {
	return param.FieldName == faithfulnessOpenAiRuntimeParam ||
		param.FieldName == faithfulnessAzureOpenAiRuntimeParam ||
		param.FieldName == nemoAzureOpenAiRuntimeParam
}

func isManagedByRetrainingPolicy(param client.RuntimeParameter) bool {
	return param.FieldName == deploymentParamName ||
		param.FieldName == retrainingPolicyIDParamName
}

func formatRuntimeParameterValue(paramType, paramValue string) (any, error) {
	switch paramType {
	case "boolean":
		return strconv.ParseBool(paramValue)
	case "numeric":
		return strconv.ParseFloat(paramValue, 64)
	default:
		return paramValue, nil
	}
}

func convertRuntimeParameterValues(
	ctx context.Context,
	tfRuntimeParameterValues basetypes.ListValue,
) (
	jsonParamsStr string,
	err error,
) {
	params, err := convertRuntimeParameterValuesToList(ctx, tfRuntimeParameterValues)
	if err != nil {
		return
	}

	jsonParams, err := json.Marshal(params)
	if err != nil {
		return
	}
	jsonParamsStr = string(jsonParams)

	return
}

func convertRuntimeParameterValuesToList(
	ctx context.Context,
	tfRuntimeParameterValues basetypes.ListValue,
) (
	params []client.RuntimeParameterValueRequest,
	err error,
) {
	runtimeParameterValues := make([]RuntimeParameterValue, 0)
	if diags := tfRuntimeParameterValues.ElementsAs(ctx, &runtimeParameterValues, false); diags.HasError() {
		err = errors.New("Error converting runtime parameter values")
		return
	}

	params = make([]client.RuntimeParameterValueRequest, len(runtimeParameterValues))
	for i, param := range runtimeParameterValues {
		var value any
		value, err = formatRuntimeParameterValue(param.Type.ValueString(), param.Value.ValueString())
		if err != nil {
			return
		}
		params[i] = client.RuntimeParameterValueRequest{
			FieldName: param.Key.ValueString(),
			Type:      param.Type.ValueString(),
			Value:     &value,
		}
	}

	return
}

func convertRuntimeParameters(
	ctx context.Context,
	tfRuntimeParameters basetypes.ListValue,
) (
	jsonParamsStr string,
	err error,
) {
	params, err := convertRuntimeParametersToList(ctx, tfRuntimeParameters)
	if err != nil {
		return
	}

	jsonParams, err := json.Marshal(params)
	if err != nil {
		return
	}
	jsonParamsStr = string(jsonParams)
	return
}

func convertRuntimeParametersToList(
	ctx context.Context,
	tfRuntimeParameters basetypes.ListValue,
) (
	params []client.RuntimeParameterRequest,
	err error,
) {
	runtimeParameters := make([]RuntimeParameterValue, 0)
	if !tfRuntimeParameters.IsNull() {
		if diags := tfRuntimeParameters.ElementsAs(ctx, &runtimeParameters, false); diags.HasError() {
			err = errors.New("Error converting runtime parameters")
			return
		}
	}

	params = make([]client.RuntimeParameterRequest, len(runtimeParameters))
	for i, param := range runtimeParameters {
		var value any
		value, err = formatRuntimeParameterValue(param.Type.ValueString(), param.Value.ValueString())
		if err != nil {
			return
		}
		params[i] = client.RuntimeParameterRequest{
			FieldName:    param.Key.ValueString(),
			Type:         param.Type.ValueString(),
			CurrentValue: &value,
		}
	}
	return
}

func runtimeParameterListElemType() types.ObjectType {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"key":   types.StringType,
			"type":  types.StringType,
			"value": types.StringType,
		},
	}
}

func listValueFromRuntimParameters(ctx context.Context, runtimeParameterValues []RuntimeParameterValue) (basetypes.ListValue, diag.Diagnostics) {
	return types.ListValueFrom(ctx, runtimeParameterListElemType(), runtimeParameterValues)
}

func prepareLocalFiles(folderPath types.String, files types.Dynamic) (localFiles []client.FileInfo, err error) {
	localFiles = make([]client.FileInfo, 0)

	if IsKnown(folderPath) {
		folder := folderPath.ValueString()
		if err = WalkSymlinkSafe(folder, func(path string, info os.FileInfo, innerErr error) error {
			if innerErr != nil {
				return innerErr
			}
			if info.IsDir() {
				return nil
			}

			pathInModel := strings.TrimPrefix(path, folder)
			pathInModel = strings.TrimPrefix(pathInModel, string(filepath.Separator))
			fileInfo, innerErr := getFileInfo(path, pathInModel)
			if innerErr != nil {
				return innerErr
			}
			localFiles = append(localFiles, fileInfo)

			return nil
		}); err != nil {
			return
		}
	}

	if IsKnown(files) && files.UnderlyingValue() != nil && IsKnown(files.UnderlyingValue()) {
		var fileTuples []FileTuple
		fileTuples, err = formatFiles(files)
		if err != nil {
			return
		}

		for _, file := range fileTuples {
			var fileInfo client.FileInfo
			fileInfo, err = getFileInfo(file.LocalPath, file.PathInModel)
			if err != nil {
				return
			}

			localFiles = append(localFiles, fileInfo)
		}
	}

	return
}

func formatFiles(files types.Dynamic) ([]FileTuple, error) {
	switch value := files.UnderlyingValue().(type) {
	case types.List:
		return handleFilesAsListOrTuple(value.Elements())
	case types.Tuple:
		return handleFilesAsListOrTuple(value.Elements())
	default:
		return nil, errors.New("files must be a list/tuple")
	}
}

func handleFilesAsListOrTuple(values []attr.Value) ([]FileTuple, error) {
	fileTuples := make([]FileTuple, 0)
	if len(values) == 0 {
		return fileTuples, nil
	}

	for i, item := range values {
		switch v := item.(type) {
		case types.List:
			var err error
			fileTuples, err = handleFileAsListOrTuple(v.Elements(), fileTuples, i)
			if err != nil {
				return nil, err
			}
		case types.Tuple:
			var err error
			fileTuples, err = handleFileAsListOrTuple(v.Elements(), fileTuples, i)
			if err != nil {
				return nil, err
			}
		case types.String:
			filePath := v.ValueString()
			fileTuples = append(fileTuples, FileTuple{
				LocalPath:   filePath,
				PathInModel: filepath.Base(filePath),
			})
		default:
			return nil, errors.New("files must be a tuple of strings or lists/tuples")
		}
	}

	return fileTuples, nil
}

func handleFileAsListOrTuple(values []attr.Value, fileTuples []FileTuple, i int) ([]FileTuple, error) {
	if len(values) < 1 || len(values) > 2 {
		return nil, fmt.Errorf("files[%d] must have 1 or 2 elements", i)
	}

	localPath, ok := values[0].(types.String)
	if !ok {
		return nil, fmt.Errorf("files[%d] has element that is not a string", i)
	}
	pathInModel := filepath.Base(localPath.ValueString())
	if len(values) == 2 {
		modelPath, ok := values[1].(types.String)
		if !ok {
			return nil, fmt.Errorf("files[%d] has element that is not a string", i)
		}
		pathInModel = modelPath.ValueString()
	}

	fileTuples = append(fileTuples, FileTuple{
		LocalPath:   localPath.ValueString(),
		PathInModel: pathInModel,
	})

	return fileTuples, nil
}

func getFileInfo(localPath, pathInModel string) (fileInfo client.FileInfo, err error) {
	var fileReader *os.File
	fileReader, err = os.Open(localPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Error opening file", err)
		return
	}
	defer fileReader.Close()

	var fileContent []byte
	fileContent, err = io.ReadAll(fileReader)
	if err != nil {
		return
	}

	// Strip leading/trailing whitespace (including \r\n from Windows CRLF)
	// This prevents storage errors when file paths contain whitespace characters
	pathInModel = strings.TrimSpace(pathInModel)

	fileInfo = client.FileInfo{
		Name:    filepath.Base(localPath),
		Path:    pathInModel,
		Content: fileContent,
	}
	return
}

func computeFolderHash(folderPath types.String) (hash types.String, err error) {
	hash = types.StringNull()
	if IsKnown(folderPath) {
		hashValue := ""
		filesInFolder := make([]string, 0)
		folder := folderPath.ValueString()
		if err = WalkSymlinkSafe(folder, func(path string, info os.FileInfo, innerErr error) error {
			if innerErr != nil {
				return innerErr
			}
			if info.IsDir() {
				return nil
			}
			filesInFolder = append(filesInFolder, path)
			return nil
		}); err != nil {
			return
		}

		// sort files to ensure consistent hash
		sort.Strings(filesInFolder)

		for _, file := range filesInFolder {
			var fileHash string
			if fileHash, err = computeFileHash(file); err != nil {
				return
			}
			hashValue += fileHash
		}

		// calculate hash of all file hashes
		hash = types.StringValue(computeHash([]byte(hashValue)))
	}

	return
}

func computeFileHash(file string) (hash string, err error) {
	// calculate hash of file contents
	var fileReader *os.File
	if fileReader, err = os.Open(file); err != nil {
		return
	}
	defer fileReader.Close()

	sha256 := sha256.New()
	if _, err = io.Copy(sha256, fileReader); err != nil {
		return
	}
	hash = hex.EncodeToString(sha256.Sum(nil))

	return
}

func computeFilesHashes(ctx context.Context, files types.Dynamic) (hashes types.List, err error) {
	hashValues := make([]string, 0)
	localFiles, err := prepareLocalFiles(types.StringUnknown(), files)
	if err != nil {
		return
	}

	for _, file := range localFiles {
		hashValues = append(hashValues, computeHash(file.Content))
	}

	// convert hashValues to types.List
	hashes, diags := types.ListValueFrom(ctx, types.StringType, hashValues)
	if diags.HasError() {
		err = errors.New(diags.Errors()[0].Detail())
		return
	}

	return
}

func computeHash(value []byte) (hash string) {
	sha256 := sha256.New()
	sha256.Write(value)
	hash = hex.EncodeToString(sha256.Sum(nil))
	return
}

func Int64ValuePointerOptional(value basetypes.Int64Value) *int64 {
	if value.IsUnknown() || value.IsNull() {
		return nil
	}

	return value.ValueInt64Pointer()
}

func Float64ValuePointerOptional(value basetypes.Float64Value) *float64 {
	if value.IsUnknown() || value.IsNull() {
		return nil
	}

	return value.ValueFloat64Pointer()
}

func StringValuePointerOptional(value basetypes.StringValue) *string {
	if value.IsUnknown() || value.IsNull() {
		return nil
	}

	return value.ValueStringPointer()
}

func BoolValuePointerOptional(value basetypes.BoolValue) *bool {
	if value.IsUnknown() || value.IsNull() {
		return nil
	}

	return value.ValueBoolPointer()
}

func convertTfStringMap(tfMap types.Map) map[string]string {
	convertedMap := make(map[string]string)
	for k, v := range tfMap.Elements() {
		if strVal, ok := v.(types.String); ok {
			convertedMap[k] = strVal.ValueString()
		}
	}
	return convertedMap
}

func convertTfStringList(input []types.String) []string {
	output := make([]string, len(input))
	for i, value := range input {
		output[i] = value.ValueString()
	}

	return output
}

func convertToTfStringList(input []string) []types.String {
	output := make([]types.String, len(input))
	for i, value := range input {
		output[i] = types.StringValue(value)
	}

	return output
}

func convertTfStringListToPtr(input []types.String) *[]string {
	output := make([]string, len(input))
	for i, value := range input {
		output[i] = value.ValueString()
	}

	return &output
}

func convertTagsToClientTags(tfTags []Tag) []client.Tag {
	clientTags := make([]client.Tag, len(tfTags))
	for i, tag := range tfTags {
		clientTags[i] = client.Tag{
			Name:  tag.Name.ValueString(),
			Value: tag.Value.ValueString(),
		}
	}
	return clientTags
}

func convertClientTagsToTfTags(clientTags []client.Tag) []Tag {
	tfTags := make([]Tag, len(clientTags))
	for i, tag := range clientTags {
		tfTags[i] = Tag{
			Name:  types.StringValue(tag.Name),
			Value: types.StringValue(tag.Value),
		}
	}
	return tfTags
}

// tagObjectType is the element type of the `tags` sets.
var tagObjectType = types.ObjectType{AttrTypes: map[string]attr.Type{
	"name":  types.StringType,
	"value": types.StringType,
}}

func convertSetTagsToClientTags(tagsSet types.Set) []client.Tag {
	if tagsSet.IsNull() || tagsSet.IsUnknown() {
		return []client.Tag{}
	}

	var tags []client.Tag
	for _, elem := range tagsSet.Elements() {
		tagObj, ok := elem.(types.Object)
		if !ok {
			continue
		}
		tagAttrs := tagObj.Attributes()

		nameAttr, nameOk := tagAttrs["name"].(types.String)
		valueAttr, valueOk := tagAttrs["value"].(types.String)

		if !nameOk || !valueOk {
			continue
		}

		tag := client.Tag{
			Name:  nameAttr.ValueString(),
			Value: valueAttr.ValueString(),
		}
		tags = append(tags, tag)
	}

	return tags
}

// normalizeTagsSet ensures that a Tags Set always has the correct ObjectType,
// converting from DynamicPseudoType or other incorrect types if necessary.
func normalizeTagsSet(ctx context.Context, tagsSet types.Set) (types.Set, diag.Diagnostics) {
	_ = ctx // ctx is kept for consistency with Terraform framework patterns
	var diags diag.Diagnostics

	// Define the correct element type for tags
	correctElementType := types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"name":  types.StringType,
			"value": types.StringType,
		},
	}

	// If null or unknown, return null Set with correct type
	if tagsSet.IsNull() || tagsSet.IsUnknown() {
		return types.SetNull(correctElementType), diags
	}

	// Always extract values and create a new Set with correct type
	// This handles both correct types and DynamicPseudoType
	tagElements := make([]attr.Value, 0)

	for _, elem := range tagsSet.Elements() {
		var nameStr, valueStr string

		// Try to extract name and value from the element
		// Handle both Object and Dynamic types
		switch v := elem.(type) {
		case types.Object:
			attrs := v.Attributes()
			if nameAttr, ok := attrs["name"].(types.String); ok {
				nameStr = nameAttr.ValueString()
			}
			if valueAttr, ok := attrs["value"].(types.String); ok {
				valueStr = valueAttr.ValueString()
			}
		case types.Dynamic:
			// Try to extract from dynamic value
			dynVal := v.UnderlyingValue()
			if dynObj, ok := dynVal.(types.Object); ok {
				attrs := dynObj.Attributes()
				if nameAttr, ok := attrs["name"].(types.String); ok {
					nameStr = nameAttr.ValueString()
				}
				if valueAttr, ok := attrs["value"].(types.String); ok {
					valueStr = valueAttr.ValueString()
				}
			}
		default:
			// Unknown type, skip this element
			continue
		}

		// Create tag object with correct type
		tagObject, tagDiags := types.ObjectValue(
			map[string]attr.Type{
				"name":  types.StringType,
				"value": types.StringType,
			},
			map[string]attr.Value{
				"name":  types.StringValue(nameStr),
				"value": types.StringValue(valueStr),
			},
		)
		if tagDiags.HasError() {
			diags.Append(tagDiags...)
			continue
		}
		tagElements = append(tagElements, tagObject)
	}

	// If no elements were extracted, return null Set (consistent with API behavior)
	if len(tagElements) == 0 {
		return types.SetNull(correctElementType), diags
	}

	// Create Set with correct type
	tagSet, setDiags := types.SetValue(correctElementType, tagElements)
	if setDiags.HasError() {
		diags.Append(setDiags...)
		return types.SetNull(correctElementType), diags
	}

	return tagSet, diags
}

func convertDynamicType(tfType types.Dynamic) any {
	switch t := tfType.UnderlyingValue().(type) {
	case types.String:
		return t.ValueString()
	case types.Int64:
		return t.ValueInt64()
	default:
		return nil
	}
}

func addEntityToUseCase(
	ctx context.Context,
	service client.Service,
	useCaseID,
	entityType,
	entityID string,
) (err error) {
	if err = service.AddEntityToUseCase(ctx, useCaseID, entityType, entityID); err != nil {
		if strings.Contains(err.Error(), "already linked to this Use Case") {
			err = nil
		}
	}

	return
}

func updateUseCasesForEntity(
	ctx context.Context,
	service client.Service,
	entityType string,
	entityID string,
	stateUseCaseIDs []types.String,
	planUseCaseIDs []types.String,
) (err error) {
	if !reflect.DeepEqual(stateUseCaseIDs, planUseCaseIDs) {
		useCasesToAdd := make([]string, 0)
		for _, useCaseID := range planUseCaseIDs {
			found := false
			for _, oldUseCaseID := range stateUseCaseIDs {
				if useCaseID.ValueString() == oldUseCaseID.ValueString() {
					found = true
					break
				}
			}
			if !found {
				useCasesToAdd = append(useCasesToAdd, useCaseID.ValueString())
			}
		}

		for _, useCaseID := range useCasesToAdd {
			traceAPICall(fmt.Sprintf("Add%sToUseCase", strings.ToUpper(entityType)))
			if err = addEntityToUseCase(ctx, service, useCaseID, entityType, entityID); err != nil {
				return
			}
		}

		useCasesToRemove := make([]string, 0)
		for _, oldUseCaseID := range stateUseCaseIDs {
			found := false
			for _, useCaseID := range planUseCaseIDs {
				if useCaseID.ValueString() == oldUseCaseID.ValueString() {
					found = true
					break
				}
			}
			if !found {
				useCasesToRemove = append(useCasesToRemove, oldUseCaseID.ValueString())
			}
		}

		for _, useCaseID := range useCasesToRemove {
			traceAPICall(fmt.Sprintf("Remove%sFromUseCase", strings.ToUpper(entityType)))
			if err = service.RemoveEntityFromUseCase(ctx, useCaseID, entityType, entityID); err != nil {
				if _, ok := err.(*client.NotFoundError); ok {
					err = nil
					continue
				}
				return
			}
		}
	}

	return
}

var zipEntryModifiedTime = time.Date(1980, time.January, 1, 0, 0, 0, 0, time.UTC)

func zipDirectory(source, target string) (content []byte, err error) {
	zipFile, err := os.Create(target)
	if err != nil {
		return
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	defer zipWriter.Close()

	err = WalkSymlinkSafe(source, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Skip the root directory itself so we only include its contents
		if path == source {
			return nil
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		// A fixed time keeps the archive, and the hash computed from it, the same for the same content.
		// A fresh checkout gives every file a new modification time.
		header.Modified = zipEntryModifiedTime

		header.Name, err = filepath.Rel(source, path)
		if err != nil {
			return err
		}
		// Normalize separators to forward slash for cross-platform consistency
		header.Name = filepath.ToSlash(header.Name)

		if info.IsDir() {
			header.Name += "/"
		} else {
			header.Method = zip.Deflate
		}

		writer, err := zipWriter.CreateHeader(header)
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()

		_, err = io.Copy(writer, file)
		return err
	})

	if err := zipWriter.Close(); err != nil {
		return nil, err
	}

	if content, err = os.ReadFile(target); err != nil {
		return
	}
	defer os.Remove(target)

	return
}

func convertSchedule(schedule Schedule) (clientSchedule client.Schedule, err error) {
	clientSchedule = client.Schedule{}
	minute, err := convertScheduleExpression(schedule.Minute)
	if err != nil {
		return
	}
	clientSchedule.Minute = minute

	hour, err := convertScheduleExpression(schedule.Hour)
	if err != nil {
		return
	}
	clientSchedule.Hour = hour

	dayOfMonth, err := convertScheduleExpression(schedule.DayOfMonth)
	if err != nil {
		return
	}
	clientSchedule.DayOfMonth = dayOfMonth

	month, err := convertScheduleExpression(schedule.Month)
	if err != nil {
		return
	}
	clientSchedule.Month = month

	dayOfWeek, err := convertScheduleExpression(schedule.DayOfWeek)
	if err != nil {
		return
	}
	clientSchedule.DayOfWeek = dayOfWeek

	return
}

func convertScheduleExpression(expression []types.String) (any, error) {
	if len(expression) == 0 {
		return nil, nil
	}

	if expression[0].ValueString() == "*" {
		return []string{"*"}, nil
	}

	convertedExpression := make([]int, 0, len(expression))
	for _, i := range expression {
		converted, err := strconv.Atoi(i.ValueString())
		if err != nil {
			return nil, err
		}
		convertedExpression = append(convertedExpression, converted)
	}

	return convertedExpression, nil
}
func convertScheduleFromAPI(clientSchedule client.Schedule) (schedule Schedule, err error) {
	schedule = Schedule{}

	convertScheduleExpressionFromAPI := func(expression any) ([]types.String, error) {
		if expression == nil {
			return nil, nil
		}

		switch v := expression.(type) {
		case []string:
			convertedExpression := make([]types.String, len(v))
			for i, val := range v {
				convertedExpression[i] = types.StringValue(val)
			}
			return convertedExpression, nil
		case []int:
			convertedExpression := make([]types.String, len(v))
			for i, val := range v {
				convertedExpression[i] = types.StringValue(strconv.Itoa(val))
			}
			return convertedExpression, nil
		case []interface{}:
			convertedExpression := make([]types.String, len(v))
			for i, val := range v {
				switch val := val.(type) {
				case string:
					convertedExpression[i] = types.StringValue(val)
				case int:
					convertedExpression[i] = types.StringValue(strconv.Itoa(val))
				case float64:
					convertedExpression[i] = types.StringValue(fmt.Sprintf("%.0f", val))
				default:
					return nil, fmt.Errorf("unsupported schedule expression type: %T", val)
				}
			}
			return convertedExpression, nil
		default:
			return nil, fmt.Errorf("unsupported schedule expression type: %T", expression)
		}
	}

	// Convert each schedule field
	minute, err := convertScheduleExpressionFromAPI(clientSchedule.Minute)
	if err != nil {
		return
	}
	schedule.Minute = minute

	hour, err := convertScheduleExpressionFromAPI(clientSchedule.Hour)
	if err != nil {
		return
	}
	schedule.Hour = hour

	dayOfMonth, err := convertScheduleExpressionFromAPI(clientSchedule.DayOfMonth)
	if err != nil {
		return
	}
	schedule.DayOfMonth = dayOfMonth

	month, err := convertScheduleExpressionFromAPI(clientSchedule.Month)
	if err != nil {
		return
	}
	schedule.Month = month

	dayOfWeek, err := convertScheduleExpressionFromAPI(clientSchedule.DayOfWeek)
	if err != nil {
		return
	}
	schedule.DayOfWeek = dayOfWeek

	return
}

func prepareTestFolder(folderPath string) (string, error) {
	// Check if the directory exists
	if _, err := os.Stat(folderPath); err == nil {
		// Remove the directory if it exists
		if err := os.RemoveAll(folderPath); err != nil {
			return "", err
		}
	}

	// Create the directory
	if err := os.Mkdir(folderPath, 0755); err != nil {
		return "", err
	}

	// Return the path to the created directory
	return filepath.Abs(folderPath)
}

// Helper functions for converting pointer values back to Terraform types.
func Int64PointerValue(ptr *int64) types.Int64 {
	if ptr == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*ptr)
}

func BoolPointerValue(ptr *bool) types.Bool {
	if ptr == nil {
		return types.BoolNull()
	}
	return types.BoolValue(*ptr)
}

func StringPointerValue(ptr *string) types.String {
	if ptr == nil {
		return types.StringNull()
	}
	return types.StringValue(*ptr)
}

// applicationResourcesAttrTypes returns the attribute types for ApplicationResources.
func applicationResourcesAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"replicas":                          types.Int64Type,
		"resource_label":                    types.StringType,
		"session_affinity":                  types.BoolType,
		"service_web_requests_on_root_path": types.BoolType,
		"health_endpoint_path":              types.StringType,
	}
}

// ApplicationResourcesFromAPI converts API ApplicationResources to basetypes.ObjectValue.
func ApplicationResourcesFromAPI(ctx context.Context, apiResources client.ApplicationResources) basetypes.ObjectValue {
	attrTypes := applicationResourcesAttrTypes()

	attrValues := map[string]attr.Value{
		"replicas":                          Int64PointerValue(apiResources.Replicas),
		"resource_label":                    StringPointerValue(apiResources.ResourceLabel),
		"session_affinity":                  BoolPointerValue(apiResources.SessionAffinity),
		"service_web_requests_on_root_path": BoolPointerValue(apiResources.ServiceWebRequestsOnRootPath),
		"health_endpoint_path":              StringPointerValue(apiResources.HealthEndpointPath),
	}

	objValue, diags := types.ObjectValue(attrTypes, attrValues)
	if diags.HasError() {
		tflog.Error(ctx, "Error creating resources ObjectValue", map[string]any{"diagnostics": diags})
		return types.ObjectNull(attrTypes)
	}

	return objValue
}

// ApplicationResourcesToAPI converts basetypes.ObjectValue to API ApplicationResources.
func ApplicationResourcesToAPI(ctx context.Context, resources basetypes.ObjectValue) (*client.ApplicationResources, diag.Diagnostics) {
	var diags diag.Diagnostics

	// Handle null/unknown
	if resources.IsNull() {
		return nil, diags
	}
	if resources.IsUnknown() {
		return nil, diags
	}

	attrs := resources.Attributes()

	apiResources := &client.ApplicationResources{}

	// Extract replicas
	if replicasAttr, ok := attrs["replicas"]; ok {
		if replicasVal, ok := replicasAttr.(types.Int64); ok && !replicasVal.IsNull() && !replicasVal.IsUnknown() {
			val := replicasVal.ValueInt64()
			apiResources.Replicas = &val
		}
	}

	// Extract resource_label
	if labelAttr, ok := attrs["resource_label"]; ok {
		if labelVal, ok := labelAttr.(types.String); ok && !labelVal.IsNull() && !labelVal.IsUnknown() {
			val := labelVal.ValueString()
			apiResources.ResourceLabel = &val
		}
	}

	// Extract session_affinity
	if affinityAttr, ok := attrs["session_affinity"]; ok {
		if affinityVal, ok := affinityAttr.(types.Bool); ok && !affinityVal.IsNull() && !affinityVal.IsUnknown() {
			val := affinityVal.ValueBool()
			apiResources.SessionAffinity = &val
		}
	}

	// Extract service_web_requests_on_root_path
	if rootPathAttr, ok := attrs["service_web_requests_on_root_path"]; ok {
		if rootPathVal, ok := rootPathAttr.(types.Bool); ok && !rootPathVal.IsNull() && !rootPathVal.IsUnknown() {
			val := rootPathVal.ValueBool()
			apiResources.ServiceWebRequestsOnRootPath = &val
		}
	}

	// Extract health_endpoint_path
	if healthPathAttr, ok := attrs["health_endpoint_path"]; ok {
		if healthPathVal, ok := healthPathAttr.(types.String); ok && !healthPathVal.IsNull() && !healthPathVal.IsUnknown() {
			val := healthPathVal.ValueString()
			apiResources.HealthEndpointPath = &val
		}
	}

	return apiResources, diags
}

// Convert ScopedLevel type to types.String.
func scopeLevelToTerraformString(scopeLevel client.ScopeLevel) types.String {
	if scopeLevel == client.NoRequirements {
		return types.StringNull()
	}
	return types.StringValue(string(scopeLevel))
}
