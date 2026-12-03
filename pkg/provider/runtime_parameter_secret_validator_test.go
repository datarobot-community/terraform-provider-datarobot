package provider

import (
	"context"
	"encoding/base64"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRuntimeParameterSecretValueValidatorNamesParameterKey(t *testing.T) {
	ctx := context.Background()
	paramSchema := schema.Schema{
		Attributes: map[string]schema.Attribute{
			"runtime_parameter_values": schema.ListNestedAttribute{
				Optional: true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"key":   schema.StringAttribute{Required: true},
						"value": schema.StringAttribute{Required: true},
					},
				},
			},
		},
	}
	paramType := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"key":   tftypes.String,
		"value": tftypes.String,
	}}
	secret := "Bearer abcdefghijklmnop1234567890"
	raw := tftypes.NewValue(
		tftypes.Object{AttributeTypes: map[string]tftypes.Type{
			"runtime_parameter_values": tftypes.List{ElementType: paramType},
		}},
		map[string]tftypes.Value{
			"runtime_parameter_values": tftypes.NewValue(tftypes.List{ElementType: paramType}, []tftypes.Value{
				tftypes.NewValue(paramType, map[string]tftypes.Value{
					"key":   tftypes.NewValue(tftypes.String, "MCP_HEADERS"),
					"value": tftypes.NewValue(tftypes.String, secret),
				}),
			}),
		},
	)

	resp := &validator.StringResponse{}
	runtimeParameterSecretValueValidator{}.ValidateString(ctx, validator.StringRequest{
		Path:        path.Root("runtime_parameter_values").AtListIndex(0).AtName("value"),
		ConfigValue: types.StringValue(secret),
		Config:      tfsdk.Config{Schema: paramSchema, Raw: raw},
	}, resp)

	warnings := resp.Diagnostics.Warnings()
	if len(warnings) != 1 {
		t.Fatalf("warnings = %d, want 1", len(warnings))
	}
	if got, want := warnings[0].Summary(), `Runtime parameter "MCP_HEADERS" looks like a secret`; got != want {
		t.Errorf("summary = %q, want %q", got, want)
	}
}

func fakeDataRobotAPIKey() string {
	secret := base64.StdEncoding.EncodeToString([]byte("0123456789abcdef0123456789abcdef"))
	return base64.StdEncoding.EncodeToString([]byte("0123456789abcdef01234567:" + secret))
}

func TestRuntimeParameterValueContainsSecret(t *testing.T) {
	cases := []struct {
		name  string
		value string
		want  bool
	}{
		{"bearer token", "Bearer abcdefghijklmnop1234567890", true},
		{"authorization header", "Authorization: Basic abcdefghijklmnop1234567890", true},
		{"JSON header map with API key", `{"Authorization": "Bearer ` + fakeDataRobotAPIKey() + `"}`, true},
		{"bare API key", fakeDataRobotAPIKey(), true},
		{"short bearer value", `{"Authorization": "Bearer token123"}`, false},
		{"URL", "https://example.com/api/v2/mcp", false},
		{"credential ID", "0123456789abcdef01234567", false},
		{"base64 that is not an API key", base64.StdEncoding.EncodeToString(make([]byte, 60)), false},
		{"empty", "", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := runtimeParameterValueContainsSecret(c.value); got != c.want {
				t.Errorf("runtimeParameterValueContainsSecret(%q) = %v, want %v", c.value, got, c.want)
			}
		})
	}
}

func TestRuntimeParameterSecretValueValidatorWarnsWithoutError(t *testing.T) {
	cases := []struct {
		name         string
		value        types.String
		wantWarnings int
	}{
		{"secret", types.StringValue("Bearer abcdefghijklmnop1234567890"), 1},
		{"plain value", types.StringValue("gpt-4o-mini"), 0},
		{"unknown", types.StringUnknown(), 0},
		{"null", types.StringNull(), 0},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			resp := &validator.StringResponse{}
			runtimeParameterSecretValueValidator{}.ValidateString(
				context.Background(),
				validator.StringRequest{Path: path.Root("value"), ConfigValue: c.value},
				resp,
			)
			if resp.Diagnostics.HasError() {
				t.Fatalf("unexpected error: %v", resp.Diagnostics)
			}
			if got := resp.Diagnostics.WarningsCount(); got != c.wantWarnings {
				t.Errorf("warnings = %d, want %d", got, c.wantWarnings)
			}
		})
	}
}
