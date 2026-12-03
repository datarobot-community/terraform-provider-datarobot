package provider

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"github.com/datarobot-community/terraform-provider-datarobot/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/resourcevalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.ResourceWithImportState = &ApplicationSourceResource{}
var _ resource.ResourceWithModifyPlan = &ApplicationSourceResource{}
var _ resource.ResourceWithConfigValidators = &ApplicationSourceResource{}

func NewApplicationSourceResource() resource.Resource {
	return &ApplicationSourceResource{}
}

type ApplicationSourceResource struct {
	provider *Provider
}

func (r *ApplicationSourceResource) Metadata(ctx context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application_source"
}

func (r *ApplicationSourceResource) Schema(ctx context.Context, req resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		// This description is used by the documentation generator and the language server.
		MarkdownDescription: "Application Source",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The ID of the Application Source.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"version_id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The version ID of the Application Source.",
			},
			"name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The name of the Application Source.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"base_environment_id": schema.StringAttribute{
				Computed:            true,
				Optional:            true,
				MarkdownDescription: "The ID of the base environment for the Application Source.",
			},
			"base_environment_version_id": schema.StringAttribute{
				Computed:            true,
				Optional:            true,
				MarkdownDescription: "The ID of the base environment version for the Application Source.",
			},
			"folder_path": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "The path to a folder containing files to build the Application Source. Each file in the folder is uploaded under path relative to a folder path.",
			},
			"folder_path_hash": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "The hash of the folder path contents.",
			},
			"files": schema.DynamicAttribute{
				Optional:            true,
				MarkdownDescription: "The list of tuples, where values in each tuple are the local filesystem path and the path the file should be placed in the Application Source. If list is of strings, then basenames will be used for tuples.",
			},
			"files_hashes": schema.ListAttribute{
				Computed:            true,
				MarkdownDescription: "The hash of file contents for each file in files.",
				ElementType:         types.StringType,
			},
			"resources": schema.SingleNestedAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The resources for the Application Source. If not specified, default values will be computed by the API based on the cluster configuration.",
				Attributes: map[string]schema.Attribute{
					"replicas": schema.Int64Attribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "The number of replicas for the Application Source. Computed by API if not specified.",
					},
					"resource_label": schema.StringAttribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "The resource label for the Application Source (e.g., 'cpu.small', 'cpu.medium'). Computed by API if not specified.",
					},
					"session_affinity": schema.BoolAttribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "Whether session affinity is enabled for the Application Source. Computed by API if not specified.",
					},
					"service_web_requests_on_root_path": schema.BoolAttribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "Whether to service web requests on the root path for the Application Source. Computed by API if not specified.",
					},
					"health_endpoint_path": schema.StringAttribute{
						Optional:            true,
						Computed:            true,
						MarkdownDescription: "Path used by the Kubernetes liveness and readiness probes. When set, takes precedence over the path derived from `service_web_requests_on_root_path`. Use this to expose a dedicated health endpoint (e.g. `/healthz`) instead of probing the root path.",
					},
				},
			},
			"runtime_parameter_values": schema.ListNestedAttribute{
				Optional: true,
				Computed: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "The name of the runtime parameter.",
						},
						"type": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "The type of the runtime parameter.",
							Validators:          RuntimeParameterTypeValidators(),
						},
						"value": schema.StringAttribute{
							Required:            true,
							MarkdownDescription: "The value of the runtime parameter (type conversion is handled internally).",
							Validators:          RuntimeParameterValueValidators(),
						},
					},
				},
			},
			"required_key_scope_level": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The API key scope level. The API Key with this level will be added in users' requests to a custom application. If set to None, no API Key will be provided.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
					stringplanmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *ApplicationSourceResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	// Prevent panic if the provider has not been configured.
	if req.ProviderData == nil {
		return
	}

	var ok bool
	if r.provider, ok = req.ProviderData.(*Provider); !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected  %T, got: %T. Please report this issue to the provider developers.", Provider{}, req.ProviderData),
		)
	}
}

func (r *ApplicationSourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ApplicationSourceResourceModel

	diags := req.Plan.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	createReq := &client.CreateApplicationSourceRequest{}
	if IsKnown(data.Name) {
		createReq.Name = data.Name.ValueString()
	}

	traceAPICall("CreateApplicationSource")
	createApplicationSourceResp, err := r.provider.service.CreateApplicationSource(ctx, createReq)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Application source", err.Error())
		return
	}
	data.ID = types.StringValue(createApplicationSourceResp.ID)
	data.Name = types.StringValue(createApplicationSourceResp.Name)

	createApplicationSourceVersionRequest := &client.CreateApplicationSourceVersionRequest{
		Label: "v1",
	}
	apiResources, diags := ApplicationResourcesToAPI(ctx, data.Resources)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	if apiResources != nil {
		createApplicationSourceVersionRequest.Resources = apiResources
	}

	if IsKnown(data.BaseEnvironmentVersionID) {
		createApplicationSourceVersionRequest.BaseEnvironmentVersionID = data.BaseEnvironmentVersionID.ValueString()
	} else {
		createApplicationSourceVersionRequest.BaseEnvironmentID = data.BaseEnvironmentID.ValueString()
	}

	if IsKnown(data.RequiredKeyScopeLevel) {
		createApplicationSourceVersionRequest.RequiredKeyScopeLevel = client.ScopeLevel(data.RequiredKeyScopeLevel.ValueString())
	}

	traceAPICall("CreateApplicationSourceVersion")
	createApplicationSourceVersionResp, err := r.provider.service.CreateApplicationSourceVersion(
		ctx,
		createApplicationSourceResp.ID,
		createApplicationSourceVersionRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Application source version", err.Error())
		return
	}
	data.VersionID = types.StringValue(createApplicationSourceVersionResp.ID)
	data.BaseEnvironmentID = types.StringValue(createApplicationSourceVersionResp.BaseEnvironmentID)
	data.BaseEnvironmentVersionID = types.StringValue(createApplicationSourceVersionResp.BaseEnvironmentVersionID)
	data.RequiredKeyScopeLevel = scopeLevelToTerraformString(createApplicationSourceVersionResp.RequiredKeyScopeLevel)

	err = r.addLocalFilesToApplicationSource(
		ctx,
		createApplicationSourceResp.ID,
		createApplicationSourceVersionResp.ID,
		data.FolderPath,
		data.Files)
	if err != nil {
		resp.Diagnostics.AddError("Error adding files to Application Source", err.Error())
		return
	}

	// runtime parameter values/parameters must be set after local files are added,
	// because the runtime parameter definitions are created in the metadata.yaml file
	if IsKnown(data.RuntimeParameterValues) && len(data.RuntimeParameterValues.Elements()) > 0 {
		if err = r.updateRuntimeParameterValuesUnified(
			ctx,
			createApplicationSourceResp.ID,
			createApplicationSourceVersionResp.ID,
			createApplicationSourceVersionResp.RequiredKeyScopeLevel,
			ApplicationSourceResourceModel{},
			data,
			false,
		); err != nil {
			resp.Diagnostics.AddError("Error setting runtime parameters for Application Source", err.Error())
			return
		}
	}

	applicationSource, err := r.provider.service.GetApplicationSource(ctx, createApplicationSourceResp.ID)
	if err != nil {
		resp.Diagnostics.AddError("Error getting Application Source", err.Error())
		return
	}

	// Always populate resources from API response (field is Computed)
	data.Resources = ApplicationResourcesFromAPI(ctx, applicationSource.LatestVersion.Resources)

	data.RuntimeParameterValues, diags = formatRuntimeParameterValuesByManagedKeys(
		ctx,
		applicationSource.LatestVersion.RuntimeParameters,
		data.RuntimeParameterValues)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, data)...)
}

func (r *ApplicationSourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ApplicationSourceResourceModel

	diags := req.State.Get(ctx, &data)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.ID.IsNull() {
		return
	}

	traceAPICall("GetApplicationSource")
	applicationSource, err := r.provider.service.GetApplicationSource(ctx, data.ID.ValueString())
	if err != nil {
		if _, ok := err.(*client.NotFoundError); ok {
			resp.Diagnostics.AddWarning(
				"Application Source not found",
				fmt.Sprintf("Application Source with ID %s is not found. Removing from state.", data.ID.ValueString()))
			resp.State.RemoveResource(ctx)
		} else {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Error getting Application Source with ID %s", data.ID.ValueString()),
				err.Error())
		}
		return
	}
	data.Name = types.StringValue(applicationSource.Name)
	data.BaseEnvironmentID = types.StringValue(applicationSource.LatestVersion.BaseEnvironmentID)
	data.BaseEnvironmentVersionID = types.StringValue(applicationSource.LatestVersion.BaseEnvironmentVersionID)

	// Always populate resources from API response (field is Computed)
	data.Resources = ApplicationResourcesFromAPI(ctx, applicationSource.LatestVersion.Resources)

	data.RuntimeParameterValues, diags = formatRuntimeParameterValuesByManagedKeys(
		ctx,
		applicationSource.LatestVersion.RuntimeParameters,
		data.RuntimeParameterValues)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	data.RequiredKeyScopeLevel = scopeLevelToTerraformString(applicationSource.LatestVersion.RequiredKeyScopeLevel)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ApplicationSourceResource) updateApplicationSourceNameIfChanged(
	ctx context.Context,
	plan, state ApplicationSourceResourceModel,
	resp *resource.UpdateResponse,
) bool {
	if plan.Name.ValueString() == state.Name.ValueString() {
		return true
	}
	traceAPICall("UpdateApplicationSource")
	_, err := r.provider.service.UpdateApplicationSource(ctx,
		plan.ID.ValueString(),
		&client.UpdateApplicationSourceRequest{
			Name: plan.Name.ValueString(),
		})
	if err != nil {
		if errors.Is(err, &client.NotFoundError{}) {
			resp.Diagnostics.AddWarning(
				"Application Source not found",
				fmt.Sprintf("Application Source with ID %s is not found. Removing from state.", plan.ID.ValueString()))
			resp.State.RemoveResource(ctx)
		} else {
			resp.Diagnostics.AddError("Error updating Application Source", err.Error())
		}
		return false
	}
	return true
}

func (r *ApplicationSourceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ApplicationSourceResourceModel

	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state ApplicationSourceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !r.updateApplicationSourceNameIfChanged(ctx, plan, state, resp) {
		return
	}

	applicationSource, err := r.provider.service.GetApplicationSource(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error getting Application Source", err.Error())
		return
	}

	// Always create a new version.
	nextLabel := nextLabelFromLatest(applicationSource.LatestVersion.Label)
	createVersionRequest := &client.CreateApplicationSourceVersionRequest{
		BaseVersion: applicationSource.LatestVersion.ID,
		Label:       nextLabel,
	}
	apiResources, diags := ApplicationResourcesToAPI(ctx, plan.Resources)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	if apiResources != nil {
		createVersionRequest.Resources = apiResources
	}

	traceAPICall("CreateApplicationSourceVersion")
	createApplicationSourceVersionResp, err := r.provider.service.CreateApplicationSourceVersion(ctx, plan.ID.ValueString(), createVersionRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Application Source version", err.Error())
		return
	}
	applicationSourceVersion := *createApplicationSourceVersionResp

	localFilesUpdated := false
	if !reflect.DeepEqual(plan.Files, state.Files) ||
		!reflect.DeepEqual(plan.FilesHashes, state.FilesHashes) ||
		plan.FolderPath != state.FolderPath ||
		plan.FolderPathHash != state.FolderPathHash {
		err = r.updateLocalFiles(ctx, state, plan, applicationSourceVersion)
		if err != nil {
			resp.Diagnostics.AddError("Error updating Application Source files", err.Error())
			return
		}
		localFilesUpdated = true
	}

	updateVersionRequest := &client.UpdateApplicationSourceVersionRequest{}
	apiResources2, diags2 := ApplicationResourcesToAPI(ctx, plan.Resources)
	if diags2.HasError() {
		resp.Diagnostics.Append(diags2...)
		return
	}
	if apiResources2 != nil {
		updateVersionRequest.Resources = apiResources2
	}

	if IsKnown(plan.BaseEnvironmentVersionID) {
		updateVersionRequest.BaseEnvironmentVersionID = plan.BaseEnvironmentVersionID.ValueString()
	} else {
		updateVersionRequest.BaseEnvironmentID = plan.BaseEnvironmentID.ValueString()
	}

	if IsKnown(plan.RequiredKeyScopeLevel) {
		updateVersionRequest.RequiredKeyScopeLevel = client.ScopeLevel(plan.RequiredKeyScopeLevel.ValueString())
	}

	traceAPICall("UpdateApplicationSourceVersion")
	_, err = r.provider.service.UpdateApplicationSourceVersion(ctx,
		plan.ID.ValueString(),
		applicationSourceVersion.ID,
		updateVersionRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Application Source version", err.Error())
		return
	}

	if err = r.updateRuntimeParameterValuesUnified(
		ctx,
		plan.ID.ValueString(),
		applicationSourceVersion.ID,
		client.ScopeLevel(plan.RequiredKeyScopeLevel.ValueString()),
		state,
		plan,
		localFilesUpdated,
	); err != nil {
		resp.Diagnostics.AddError("Error updating runtime parameters for Application Source", err.Error())
		return
	}

	applicationSource, err = r.provider.service.GetApplicationSource(ctx, plan.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error getting Application Source", err.Error())
		return
	}
	plan.VersionID = types.StringValue(applicationSource.LatestVersion.ID)
	plan.BaseEnvironmentID = types.StringValue(applicationSource.LatestVersion.BaseEnvironmentID)
	plan.BaseEnvironmentVersionID = types.StringValue(applicationSource.LatestVersion.BaseEnvironmentVersionID)
	plan.RequiredKeyScopeLevel = scopeLevelToTerraformString(applicationSource.LatestVersion.RequiredKeyScopeLevel)

	// Always populate resources from API response (field is Computed)
	plan.Resources = ApplicationResourcesFromAPI(ctx, applicationSource.LatestVersion.Resources)

	plan.RuntimeParameterValues, diags = formatRuntimeParameterValuesByManagedKeys(
		ctx,
		applicationSource.LatestVersion.RuntimeParameters,
		plan.RuntimeParameterValues)
	if diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, plan)...)
}

func (r *ApplicationSourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ApplicationSourceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	traceAPICall("DeleteApplicationSource")
	err := r.provider.service.DeleteApplicationSource(ctx, data.ID.ValueString())
	if err != nil {
		if !errors.Is(err, &client.NotFoundError{}) {
			resp.Diagnostics.AddError("Error deleting Application Source", err.Error())
			return
		}
	}
}

func (r *ApplicationSourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r ApplicationSourceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() {
		// Resource is being destroyed
		return
	}

	var plan ApplicationSourceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	filesHashes, err := computeFilesHashes(ctx, plan.Files)
	if err != nil {
		resp.Diagnostics.AddError("Error calculating files hashes", err.Error())
		return
	}
	plan.FilesHashes = filesHashes

	folderPathHash, err := computeFolderHash(plan.FolderPath)
	if err != nil {
		resp.Diagnostics.AddError("Error calculating folder path hash", err.Error())
		return
	}
	plan.FolderPathHash = folderPathHash

	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if req.State.Raw.IsNull() {
		// resource is being created
		resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
		return
	}

	var state ApplicationSourceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !IsKnown(plan.BaseEnvironmentID) {
		if plan.BaseEnvironmentVersionID == state.BaseEnvironmentVersionID {
			plan.BaseEnvironmentID = state.BaseEnvironmentID
		}
	}

	if !IsKnown(plan.BaseEnvironmentVersionID) {
		if plan.BaseEnvironmentID == state.BaseEnvironmentID {
			plan.BaseEnvironmentVersionID = state.BaseEnvironmentVersionID
		}
	}

	if !reflect.DeepEqual(plan.FilesHashes, state.FilesHashes) ||
		plan.FolderPathHash != state.FolderPathHash {
		plan.VersionID = types.StringUnknown()
	}

	if plan.RequiredKeyScopeLevel.IsUnknown() {
		plan.RequiredKeyScopeLevel = state.RequiredKeyScopeLevel
	}

	if !IsKnown(plan.RuntimeParameterValues) {
		plan.RuntimeParameterValues, _ = listValueFromRuntimParameters(ctx, []RuntimeParameterValue{})
	}

	resp.Diagnostics.Append(resp.Plan.Set(ctx, &plan)...)
}

func (r ApplicationSourceResource) ConfigValidators(ctx context.Context) []resource.ConfigValidator {
	return []resource.ConfigValidator{
		resourcevalidator.AtLeastOneOf(
			path.MatchRoot("base_environment_id"),
			path.MatchRoot("base_environment_version_id"),
		),
	}
}

// updateRuntimeParameterValuesUnified updates runtime parameters on an Application Source version.
// It probes the v2 API first and falls back to v1 (with nil entries for removed params) when v2 is unavailable.
func (r *ApplicationSourceResource) updateRuntimeParameterValuesUnified(
	ctx context.Context,
	sourceID, versionID string,
	requiredKeyScopeLevel client.ScopeLevel,
	state, plan ApplicationSourceResourceModel,
	localFilesUpdated bool,
) error {
	runtimeParamsChanged := !plan.RuntimeParameterValues.Equal(state.RuntimeParameterValues)
	reapplyAfterLocalFiles := localFilesUpdated &&
		IsKnown(plan.RuntimeParameterValues) &&
		len(plan.RuntimeParameterValues.Elements()) > 0
	if !runtimeParamsChanged && !reapplyAfterLocalFiles {
		return nil
	}

	v2Payload, err := convertRuntimeParameters(ctx, plan.RuntimeParameterValues)
	if err != nil {
		return fmt.Errorf("converting runtime parameters (v2 format): %w", err)
	}

	traceAPICall("UpdateApplicationSourceVersion")
	_, err = r.provider.service.UpdateApplicationSourceVersion(ctx, sourceID, versionID, &client.UpdateApplicationSourceVersionRequest{
		RuntimeParameters:     v2Payload,
		RequiredKeyScopeLevel: requiredKeyScopeLevel,
	})

	if err != nil && isNewRuntimeParametersAttrNotSupportedError(err) {
		v1Payload, err := buildV1RuntimeParamPayload(ctx, state.RuntimeParameterValues, plan.RuntimeParameterValues)
		if err != nil {
			return err
		}
		if v1Payload == "" {
			return nil
		}
		traceAPICall("UpdateApplicationSourceVersion")
		if _, err = r.provider.service.UpdateApplicationSourceVersion(ctx, sourceID, versionID, &client.UpdateApplicationSourceVersionRequest{
			RuntimeParameterValues: v1Payload,
			RequiredKeyScopeLevel:  requiredKeyScopeLevel,
		}); err != nil {
			return fmt.Errorf("setting Application Source runtime parameter values (v1 fallback): %w", err)
		}
		return nil
	}

	if err != nil {
		return fmt.Errorf("setting Application Source runtime parameter values: %w", err)
	}
	return nil
}

func (r *ApplicationSourceResource) addLocalFilesToApplicationSource(
	ctx context.Context,
	id string,
	versionId string,
	folderPath types.String,
	files types.Dynamic,
) (
	err error,
) {
	localFiles, err := prepareLocalFiles(folderPath, files)
	if err != nil {
		return
	}

	tflog.Debug(ctx, "Uploading files in batches", map[string]interface{}{
		"total_files": len(localFiles),
		"batch_size":  100,
	})

	// Upload files in batches of 100 to avoid API limits
	batchSize := 100
	for i := 0; i < len(localFiles); i += batchSize {
		end := i + batchSize
		if end > len(localFiles) {
			end = len(localFiles)
		}
		batch := localFiles[i:end]

		tflog.Debug(ctx, "Uploading file batch", map[string]interface{}{
			"batch_start": i + 1,
			"batch_end":   end,
			"batch_count": len(batch),
		})

		traceAPICall("UpdateApplicationSourceVersion")
		_, err = r.provider.service.UpdateApplicationSourceVersionFiles(ctx, id, versionId, batch)
		if err != nil {
			return fmt.Errorf("failed to upload file batch %d-%d: %w", i+1, end, err)
		}
	}

	return
}

func (r *ApplicationSourceResource) updateLocalFiles(
	ctx context.Context,
	state ApplicationSourceResourceModel,
	plan ApplicationSourceResourceModel,
	applicationSourceVersion client.ApplicationSourceVersion,
) (
	err error,
) {
	filesToDelete := make([]string, 0)
	for _, item := range applicationSourceVersion.Items {
		if item.FileSource == "local" {
			filesToDelete = append(filesToDelete, item.ID)
		}
	}

	if len(filesToDelete) > 0 {
		tflog.Debug(ctx, "Deleting files in batches", map[string]interface{}{
			"total_files": len(filesToDelete),
			"batch_size":  100,
		})

		// Delete files in batches of 100 to avoid API limits
		batchSize := 100
		for i := 0; i < len(filesToDelete); i += batchSize {
			end := i + batchSize
			if end > len(filesToDelete) {
				end = len(filesToDelete)
			}
			batchToDelete := filesToDelete[i:end]

			tflog.Debug(ctx, "Deleting file batch", map[string]interface{}{
				"batch_start": i + 1,
				"batch_end":   end,
				"batch_count": len(batchToDelete),
			})

			traceAPICall("UpdateApplicationSourceVersion")
			_, err = r.provider.service.UpdateApplicationSourceVersion(
				ctx,
				state.ID.ValueString(),
				applicationSourceVersion.ID,
				&client.UpdateApplicationSourceVersionRequest{
					FilesToDelete:         batchToDelete,
					RequiredKeyScopeLevel: client.ScopeLevel(plan.RequiredKeyScopeLevel.ValueString()), // not overriding RequiredKeyScopeLevel with None
				})
			if err != nil {
				return fmt.Errorf("failed to delete file batch %d-%d: %w", i+1, end, err)
			}
		}
	}

	err = r.addLocalFilesToApplicationSource(
		ctx,
		state.ID.ValueString(),
		applicationSourceVersion.ID,
		plan.FolderPath,
		plan.Files,
	)

	return
}
