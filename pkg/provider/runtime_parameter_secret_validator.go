package provider

import (
	"context"
	"encoding/base64"
	"regexp"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

const runtimeParameterTokenValue = `[A-Za-z0-9\-._~+/]{16,}=*`

// Keep in sync with contains_secret in the DataRobot API, which can reject these values.
var (
	authorizationHeaderPattern = regexp.MustCompile(
		`(?i)\bbearer\s+` + runtimeParameterTokenValue +
			`|\bauthorization\s*:\s*(?:[A-Za-z]+\s+)?` + runtimeParameterTokenValue,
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

func (runtimeParameterSecretValueValidator) ValidateString(
	_ context.Context,
	req validator.StringRequest,
	resp *validator.StringResponse,
) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}
	if runtimeParameterValueContainsSecret(req.ConfigValue.ValueString()) {
		resp.Diagnostics.AddAttributeWarning(
			req.Path,
			"Runtime parameter value looks like a secret",
			"This value looks like an API key or an authorization header. A runtime parameter value is "+
				"stored in plain text and is visible to anyone who can view the parameter, including in "+
				"previous versions. Store the secret in a datarobot_api_token_credential and pass its ID "+
				"in a runtime parameter of type \"credential\". DataRobot can be configured to reject "+
				"such values.",
		)
	}
}

func RuntimeParameterValueValidators() []validator.String {
	return []validator.String{runtimeParameterSecretValueValidator{}}
}
