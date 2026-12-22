package provider

import (
	"context"
	"fmt"
	"net/http"
	"regexp"

	"github.com/datarobot-community/terraform-provider-datarobot/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	appOAuthCreateScopesHint = "This DataRobot version may not support custom scopes for OAuth providers. If so, remove 'scopes' from the configuration."
	appOAuthEditScopesHint   = "This DataRobot environment may not support editing the scopes of an existing OAuth provider."
)

// The API splits scopes on whitespace, so an entry that contains any would never match state.
var appOAuthScopeRegex = regexp.MustCompile(`^\S+$`)

// Ensure provider defined types fully satisfy framework interfaces.
var _ resource.Resource = &AppOAuthResource{}
var _ resource.ResourceWithImportState = &AppOAuthResource{}

func NewAppOAuthResource() resource.Resource {
	return &AppOAuthResource{}
}

type AppOAuthResource struct {
	provider *Provider
}

func (r *AppOAuthResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_app_oauth"
}

func (r *AppOAuthResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Resource for managing OAuth providers in DataRobot. This resource allows you to create, read, update, and delete OAuth provider configurations.",

		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier for the OAuth provider.",
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Name of the OAuth provider.",
			},
			"org_id": schema.StringAttribute{
				Computed:    true,
				Description: "Organization ID associated with the OAuth provider.",
			},
			"type": schema.StringAttribute{
				Required:    true,
				Description: "Type of the OAuth provider, e.g., 'google', 'box', etc.",
			},

			"client_id": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "OAuth client ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"client_secret": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "OAuth client secret.",
			},
			"secure_config_id": schema.StringAttribute{
				Computed:    true,
				Description: "Secure config ID for the OAuth provider.",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Status of the OAuth provider.",
			},
			"scopes": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "OAuth scopes to request, in any order. They replace the default scopes of the provider type, " +
					"so include every scope you need, such as 'offline_access' if the type requires it for refresh tokens. " +
					"Removing this attribute, or setting it to an empty set, resets the provider to the defaults. " +
					"If it was never set, scopes set outside Terraform are left as they are. " +
					"After importing a provider with custom scopes, copy them into the configuration to keep them. " +
					"Adding a scope requires users to authorize again. " +
					"Setting or changing scopes may not be available in all DataRobot environments.",
				Validators: []validator.Set{
					setvalidator.NoNullValues(),
					setvalidator.ValueStringsAre(
						stringvalidator.RegexMatches(appOAuthScopeRegex, "must not be empty or contain whitespace"),
					),
				},
			},
		},
	}
}

func (r *AppOAuthResource) Configure(ctx context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *AppOAuthResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data AppOAuthResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	scopes, diags := appOAuthScopesFromSet(ctx, data.Scopes)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	request := &client.CreateAppOAuthProviderRequest{
		Name:         data.Name.ValueString(),
		Type:         data.Type.ValueString(),
		ClientID:     data.ClientID.ValueString(),
		ClientSecret: data.ClientSecret.ValueString(),
		Scopes:       scopes,
	}

	traceAPICall("CreateAppOAuthProvider")
	createResp, err := r.provider.service.CreateAppOAuthProvider(ctx, request)
	if err != nil {
		resp.Diagnostics.AddError(
			"Error creating OAuth provider",
			fmt.Sprintf("Could not create OAuth provider: %s", err),
		)
		return
	}
	data.ID = types.StringValue(createResp.ID)
	data.SecureConfigID = types.StringValue(createResp.SecureConfigID)
	data.OrgID = types.StringValue(createResp.OrgID)
	data.Status = types.StringValue(createResp.Status)
	if len(scopes) > 0 {
		resp.Diagnostics.Append(applyAppOAuthScopesResponse(ctx, &data, createResp.CustomScopes, appOAuthCreateScopesHint)...)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *AppOAuthResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data AppOAuthResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.ID.IsNull() {
		return
	}

	traceAPICall("GetAppOAuthProvider")
	getResp, err := r.provider.service.GetAppOAuthProvider(ctx, data.ID.ValueString())
	if err != nil {
		if _, ok := err.(*client.NotFoundError); ok {
			resp.Diagnostics.AddWarning(
				"OAuth provider not found",
				fmt.Sprintf("OAuth provider with ID %s is not found. Removing from state.", data.ID.ValueString()))
			resp.State.RemoveResource(ctx)
		} else {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Error getting OAuth provider with ID %s", data.ID.ValueString()),
				err.Error())
		}
		return
	}
	// Import sets only the ID, so a null name means this read has to fill in the scopes.
	// Otherwise, scopes that the configuration doesn't manage stay out of state, so that a
	// plan never proposes to reset them.
	isImport := data.Name.IsNull()
	if len(getResp.CustomScopes) > 0 {
		if isImport || !data.Scopes.IsNull() {
			scopes, diags := types.SetValueFrom(ctx, types.StringType, getResp.CustomScopes)
			resp.Diagnostics.Append(diags...)
			data.Scopes = scopes
		}
	} else if len(data.Scopes.Elements()) > 0 {
		data.Scopes = types.SetNull(types.StringType)
	}

	data.ID = types.StringValue(getResp.ID)
	data.Name = types.StringValue(getResp.Name)
	data.OrgID = types.StringValue(getResp.OrgID)
	data.Type = types.StringValue(getResp.Type)
	data.ClientID = types.StringValue(getResp.ClientID)
	data.SecureConfigID = types.StringValue(getResp.SecureConfigID)
	data.Status = types.StringValue(getResp.Status)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
func (r *AppOAuthResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan AppOAuthResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var state AppOAuthResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.ID.IsNull() {
		resp.Diagnostics.AddError(
			"Invalid Resource ID",
			"Cannot update OAuth provider without a valid ID.",
		)
		return
	}

	request := &client.UpdateAppOAuthProviderRequest{}
	// Only update fields that have changed
	if plan.Name != state.Name && !plan.Name.IsNull() {
		request.Name = plan.Name.ValueString()
	}
	if plan.ClientSecret != state.ClientSecret && !plan.ClientSecret.IsNull() {
		request.ClientSecret = plan.ClientSecret.ValueString()
	}

	planScopes, diags := appOAuthScopesFromSet(ctx, plan.Scopes)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// A null state can hide scopes set outside Terraform, so an explicit empty set is always sent.
	scopesChanged := !plan.Scopes.Equal(state.Scopes) &&
		(!plan.Scopes.IsNull() || len(state.Scopes.Elements()) > 0)
	if scopesChanged {
		request.Scopes = &planScopes
	}

	if request.Name == "" && request.ClientSecret == "" && request.Scopes == nil {
		if !plan.Scopes.Equal(state.Scopes) {
			state.Scopes = plan.Scopes
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
		resp.Diagnostics.AddWarning(
			"Invalid Update Request",
			"At least one of 'name', 'client_secret' or 'scopes' must be provided for update.",
		)
		return
	}
	traceAPICall("UpdateAppOAuthProvider")
	updateResp, err := r.provider.service.UpdateAppOAuthProvider(ctx, state.ID.ValueString(), request)
	if err != nil {
		detail := fmt.Sprintf("Could not update OAuth provider with ID %s: %s", state.ID.ValueString(), err)
		if scopesChanged && client.HTTPStatus(err) == http.StatusUnprocessableEntity {
			detail += "\n\n" + appOAuthEditScopesHint
		}
		resp.Diagnostics.AddError("Error updating OAuth provider", detail)
		return
	}
	plan.ID = types.StringValue(updateResp.ID)
	plan.Name = types.StringValue(updateResp.Name)
	plan.OrgID = types.StringValue(updateResp.OrgID)
	plan.Type = types.StringValue(updateResp.Type)
	plan.ClientID = types.StringValue(updateResp.ClientID)
	plan.SecureConfigID = types.StringValue(updateResp.SecureConfigID)
	plan.Status = types.StringValue(updateResp.Status)
	if scopesChanged {
		resp.Diagnostics.Append(applyAppOAuthScopesResponse(ctx, &plan, updateResp.CustomScopes, appOAuthEditScopesHint)...)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *AppOAuthResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data AppOAuthResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.ID.IsNull() {
		return
	}

	traceAPICall("DeleteAppOAuthProvider")
	err := r.provider.service.DeleteAppOAuthProvider(ctx, data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error deleting OAuth provider",
			fmt.Sprintf("Could not delete OAuth provider with ID %s: %s", data.ID.ValueString(), err),
		)
		return
	}
}

func (r *AppOAuthResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// appOAuthScopesFromSet returns the scopes in set, and a non-nil empty slice for a null set.
func appOAuthScopesFromSet(ctx context.Context, set types.Set) ([]string, diag.Diagnostics) {
	scopes := []string{}
	if set.IsNull() {
		return scopes, nil
	}
	diags := set.ElementsAs(ctx, &scopes, false)
	return scopes, diags
}

// applyAppOAuthScopesResponse checks that the API applied the scopes in data. An environment
// that can't set or edit scopes saves the other fields and ignores the scopes without an error.
// In that case, data gets the scopes the API reports, so that state holds what was really saved,
// and the error ends with hint.
func applyAppOAuthScopesResponse(ctx context.Context, data *AppOAuthResourceModel, customScopes []string, hint string) diag.Diagnostics {
	actual, diags := types.SetValueFrom(ctx, types.StringType, customScopes)
	if diags.HasError() {
		return diags
	}
	if len(customScopes) == 0 {
		if len(data.Scopes.Elements()) == 0 {
			return diags
		}
		actual = types.SetNull(types.StringType)
	}
	if actual.Equal(data.Scopes) {
		return diags
	}

	diags.AddAttributeError(
		path.Root("scopes"),
		"OAuth provider scopes were not applied",
		fmt.Sprintf("DataRobot saved OAuth provider %s, but its scopes don't match the configuration. Requested: %s. Actual: %s.\n\n%s",
			data.ID.ValueString(), data.Scopes, actual, hint),
	)
	data.Scopes = actual
	return diags
}
