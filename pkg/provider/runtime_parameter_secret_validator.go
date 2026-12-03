package provider

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const opaqueValuePattern = `[A-Za-z0-9\-._~+/]{16,}=*`

// Keep in sync with contains_secret in the DataRobot API, which can reject these values.
var (
	authorizationHeaderPattern = regexp.MustCompile(
		`(?i)\bbearer\s+` + opaqueValuePattern +
			`|\bauthorization\s*:\s*(?:[A-Za-z]+\s+)?` + opaqueValuePattern,
	)
	base64TokenPattern = regexp.MustCompile(`[A-Za-z0-9+/]{36,}={0,2}`)
	// DataRobot API keys are base64("<24-hex key ObjectId>:<secret>").
	dataRobotAPIKeyContentPattern = regexp.MustCompile(`^[0-9a-f]{24}:\S+$`)
)

func containsDataRobotAPIKey(value string) bool {
	for _, token := range base64TokenPattern.FindAllString(value, -1) {
		decoded, err := base64.StdEncoding.DecodeString(token)
		if err != nil || !utf8.Valid(decoded) {
			continue
		}
		if dataRobotAPIKeyContentPattern.Match(decoded) {
			return true
		}
	}
	return false
}

func runtimeParameterValueContainsSecret(value string) bool {
	return authorizationHeaderPattern.MatchString(value) || containsDataRobotAPIKey(value)
}

type runtimeParameterSecretValueValidator struct{}

var _ validator.String = runtimeParameterSecretValueValidator{}

func (runtimeParameterSecretValueValidator) Description(_ context.Context) string {
	return "Warns when a runtime parameter value looks like an API key or an authorization header."
}

func (v runtimeParameterSecretValueValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func runtimeParameterSecretWarningSummary(ctx context.Context, req validator.StringRequest) string {
	const genericSummary = "Runtime parameter value looks like a secret"
	if req.Config.Schema == nil {
		return genericSummary
	}
	var key types.String
	diags := req.Config.GetAttribute(ctx, req.Path.ParentPath().AtName("key"), &key)
	if diags.HasError() || key.IsNull() || key.IsUnknown() {
		return genericSummary
	}
	return fmt.Sprintf("Runtime parameter %q looks like a secret", key.ValueString())
}

func (runtimeParameterSecretValueValidator) ValidateString(
	ctx context.Context,
	req validator.StringRequest,
	resp *validator.StringResponse,
) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if runtimeParameterValueContainsSecret(req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeWarning(
			req.Path,
			runtimeParameterSecretWarningSummary(ctx, req),
			"The value is stored in plain text and visible to anyone with access. "+
				"Use a \"credential\" parameter with a datarobot_api_token_credential instead.",
		)
	}
}

func RuntimeParameterValueValidators() []validator.String {
	return []validator.String{runtimeParameterSecretValueValidator{}}
}
