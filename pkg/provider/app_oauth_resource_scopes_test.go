package provider

import (
	"context"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/datarobot-community/terraform-provider-datarobot/internal/client"
	mock_client "github.com/datarobot-community/terraform-provider-datarobot/mock"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const appOAuthTestResource = "datarobot_app_oauth.test"

// fakeAppOAuthAPI is an in-memory OAuth providers API behind the mock service. Like the real
// one, it leaves customScopes out when a provider uses the defaults. With scopeEditing off, it
// ignores scopes in a PATCH, and refuses a PATCH that contains nothing else. With
// dropCreateScopes on, it ignores scopes at creation, like versions without custom scopes.
type fakeAppOAuthAPI struct {
	mu               sync.Mutex
	scopeEditing     bool
	dropCreateScopes bool
	providers        map[string]*client.AppOAuthProviderResponse
	creates          []client.CreateAppOAuthProviderRequest
	updates          []client.UpdateAppOAuthProviderRequest
}

func newFakeAppOAuthAPI(t *testing.T) *fakeAppOAuthAPI {
	t.Helper()
	api := &fakeAppOAuthAPI{scopeEditing: true, providers: map[string]*client.AppOAuthProviderResponse{}}

	mockService := mock_client.NewMockService(gomock.NewController(t))
	t.Cleanup(HookGlobal(&NewService, func(c *client.Client) client.Service { return mockService }))
	mockAPIKey(t)
	t.Setenv(DataRobotApiKeyEnvVar, "fake")

	mockService.EXPECT().CreateAppOAuthProvider(gomock.Any(), gomock.Any()).DoAndReturn(api.create).AnyTimes()
	mockService.EXPECT().GetAppOAuthProvider(gomock.Any(), gomock.Any()).DoAndReturn(api.get).AnyTimes()
	mockService.EXPECT().UpdateAppOAuthProvider(gomock.Any(), gomock.Any(), gomock.Any()).DoAndReturn(api.update).AnyTimes()
	mockService.EXPECT().DeleteAppOAuthProvider(gomock.Any(), gomock.Any()).DoAndReturn(api.delete).AnyTimes()
	return api
}

func (f *fakeAppOAuthAPI) create(_ context.Context, req *client.CreateAppOAuthProviderRequest) (*client.AppOAuthProviderResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.creates = append(f.creates, *req)
	p := &client.AppOAuthProviderResponse{
		ID: uuid.NewString(), Name: req.Name, Type: req.Type, ClientID: req.ClientID,
		OrgID: "org", SecureConfigID: "config", Status: "active", CustomScopes: slices.Clone(req.Scopes),
	}
	if f.dropCreateScopes {
		p.CustomScopes = nil
	}
	f.providers[p.ID] = p
	resp := *p
	return &resp, nil
}

func (f *fakeAppOAuthAPI) get(_ context.Context, id string) (*client.AppOAuthProviderResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	p, ok := f.providers[id]
	if !ok {
		return nil, client.NewNotFoundError(id)
	}
	resp := *p
	return &resp, nil
}

func (f *fakeAppOAuthAPI) update(_ context.Context, id string, req *client.UpdateAppOAuthProviderRequest) (*client.AppOAuthProviderResponse, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.updates = append(f.updates, *req)
	p, ok := f.providers[id]
	if !ok {
		return nil, client.NewNotFoundError(id)
	}
	if req.Name == "" && req.ClientSecret == "" && (req.Scopes == nil || !f.scopeEditing) {
		return nil, &client.GenericError{Message: "at least one field must be provided", StatusCode: http.StatusUnprocessableEntity}
	}
	if req.Name != "" {
		p.Name = req.Name
	}
	if req.Scopes != nil && f.scopeEditing {
		p.CustomScopes = slices.Clone(*req.Scopes)
	}
	resp := *p
	return &resp, nil
}

func (f *fakeAppOAuthAPI) delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.providers, id)
	return nil
}

// setServerScopes changes the scopes of every provider outside Terraform.
func (f *fakeAppOAuthAPI) setServerScopes(scopes ...string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, p := range f.providers {
		p.CustomScopes = scopes
	}
}

// expectUpdates checks the PATCH requests sent since the last call, written as "name=x",
// "secret" and "scopes=[a b]", and that no provider was created besides the first.
func (f *fakeAppOAuthAPI) expectUpdates(want ...string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		var got []string
		for _, u := range f.updates {
			var parts []string
			if u.Name != "" {
				parts = append(parts, "name="+u.Name)
			}
			if u.ClientSecret != "" {
				parts = append(parts, "secret")
			}
			if u.Scopes != nil {
				parts = append(parts, fmt.Sprintf("scopes=%v", slices.Sorted(slices.Values(*u.Scopes))))
			}
			got = append(got, strings.Join(parts, " "))
		}
		f.updates = nil
		if !slices.Equal(got, want) {
			return fmt.Errorf("PATCH requests: got %q, want %q", got, want)
		}
		if len(f.creates) != 1 {
			return fmt.Errorf("expected one create, got %d", len(f.creates))
		}
		return nil
	}
}

// appOAuthScopesConfig renders a config. scopes is an HCL expression, or empty to leave it out.
func appOAuthScopesConfig(name, scopes string) string {
	if scopes != "" {
		scopes = "scopes = " + scopes
	}
	return fmt.Sprintf(`
resource "datarobot_app_oauth" "test" {
  name          = %q
  type          = "box"
  client_id     = "id"
  client_secret = "secret"
  %s
}
`, name, scopes)
}

func checkAppOAuthScopes(scopes ...string) resource.TestCheckFunc {
	checks := []resource.TestCheckFunc{
		resource.TestCheckResourceAttr(appOAuthTestResource, "scopes.#", fmt.Sprint(len(scopes))),
	}
	for _, s := range scopes {
		checks = append(checks, resource.TestCheckTypeSetElemAttr(appOAuthTestResource, "scopes.*", s))
	}
	return resource.ComposeAggregateTestCheckFunc(checks...)
}

var checkAppOAuthNoScopes = resource.TestCheckNoResourceAttr(appOAuthTestResource, "scopes.#")

func runAppOAuthScopesTest(t *testing.T, steps ...resource.TestStep) {
	t.Helper()
	resource.Test(t, resource.TestCase{
		IsUnitTest:               true,
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps:                    steps,
	})
}

func expectAppOAuthEmptyPlan() resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}}
}

func expectAppOAuthInPlaceUpdate() resource.ConfigPlanChecks {
	return resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
		plancheck.ExpectResourceAction(appOAuthTestResource, plancheck.ResourceActionUpdate),
	}}
}

// A configuration written before the attribute existed keeps working as it did, including when
// the scopes were set outside Terraform.
func TestIntegrationAppOAuthScopesUnmanaged(t *testing.T) {
	api := newFakeAppOAuthAPI(t)
	runAppOAuthScopesTest(t,
		resource.TestStep{
			Config: appOAuthScopesConfig("a", ""),
			Check: resource.ComposeAggregateTestCheckFunc(
				checkAppOAuthNoScopes,
				func(*terraform.State) error {
					if len(api.creates) != 1 || len(api.creates[0].Scopes) != 0 {
						return fmt.Errorf("unexpected creates: %+v", api.creates)
					}
					return nil
				},
			),
		},
		resource.TestStep{
			Config:           appOAuthScopesConfig("a", ""),
			ConfigPlanChecks: expectAppOAuthEmptyPlan(),
		},
		resource.TestStep{
			PreConfig:        func() { api.setServerScopes("x") },
			Config:           appOAuthScopesConfig("a", ""),
			ConfigPlanChecks: expectAppOAuthEmptyPlan(),
			Check:            checkAppOAuthNoScopes,
		},
		resource.TestStep{
			Config: appOAuthScopesConfig("b", ""),
			Check:  resource.ComposeAggregateTestCheckFunc(checkAppOAuthNoScopes, api.expectUpdates("name=b")),
		},
	)
}

func TestIntegrationAppOAuthScopesUpdate(t *testing.T) {
	api := newFakeAppOAuthAPI(t)
	runAppOAuthScopesTest(t,
		resource.TestStep{
			Config: appOAuthScopesConfig("a", `["x", "y"]`),
			Check: resource.ComposeAggregateTestCheckFunc(
				checkAppOAuthScopes("x", "y"),
				func(*terraform.State) error {
					if got := slices.Sorted(slices.Values(api.creates[0].Scopes)); !slices.Equal(got, []string{"x", "y"}) {
						return fmt.Errorf("unexpected create scopes: %v", got)
					}
					return nil
				},
			),
		},
		// Reordered in the configuration, and then on the server.
		resource.TestStep{
			Config:           appOAuthScopesConfig("a", `["y", "x"]`),
			ConfigPlanChecks: expectAppOAuthEmptyPlan(),
		},
		resource.TestStep{
			PreConfig:        func() { api.setServerScopes("y", "x") },
			Config:           appOAuthScopesConfig("a", `["x", "y"]`),
			ConfigPlanChecks: expectAppOAuthEmptyPlan(),
			Check:            api.expectUpdates(),
		},
		resource.TestStep{
			Config:           appOAuthScopesConfig("a", `["x", "y", "z"]`),
			ConfigPlanChecks: expectAppOAuthInPlaceUpdate(),
			Check:            resource.ComposeAggregateTestCheckFunc(checkAppOAuthScopes("x", "y", "z"), api.expectUpdates("scopes=[x y z]")),
		},
		resource.TestStep{
			Config:           appOAuthScopesConfig("a", `["z"]`),
			ConfigPlanChecks: expectAppOAuthInPlaceUpdate(),
			Check:            resource.ComposeAggregateTestCheckFunc(checkAppOAuthScopes("z"), api.expectUpdates("scopes=[z]")),
		},
		resource.TestStep{
			Config: appOAuthScopesConfig("b", `["z"]`),
			Check:  resource.ComposeAggregateTestCheckFunc(checkAppOAuthScopes("z"), api.expectUpdates("name=b")),
		},
		resource.TestStep{
			Config: appOAuthScopesConfig("c", `["x"]`),
			Check:  resource.ComposeAggregateTestCheckFunc(checkAppOAuthScopes("x"), api.expectUpdates("name=c scopes=[x]")),
		},
	)
}

func TestIntegrationAppOAuthScopesRemoval(t *testing.T) {
	api := newFakeAppOAuthAPI(t)
	runAppOAuthScopesTest(t,
		resource.TestStep{Config: appOAuthScopesConfig("a", `["x"]`)},
		resource.TestStep{
			Config:           appOAuthScopesConfig("a", ""),
			ConfigPlanChecks: expectAppOAuthInPlaceUpdate(),
			Check:            resource.ComposeAggregateTestCheckFunc(checkAppOAuthNoScopes, api.expectUpdates("scopes=[]")),
		},
		// Null to empty sends a reset, because scopes may have been set outside Terraform.
		resource.TestStep{
			PreConfig: func() { api.setServerScopes("y") },
			Config:    appOAuthScopesConfig("a", "[]"),
			Check:     resource.ComposeAggregateTestCheckFunc(checkAppOAuthScopes(), api.expectUpdates("scopes=[]")),
		},
		// Empty to null changes only state.
		resource.TestStep{
			Config: appOAuthScopesConfig("a", ""),
			Check:  resource.ComposeAggregateTestCheckFunc(checkAppOAuthNoScopes, api.expectUpdates()),
		},
		resource.TestStep{
			Config: appOAuthScopesConfig("a", `["x"]`),
			Check:  api.expectUpdates("scopes=[x]"),
		},
		resource.TestStep{
			Config: appOAuthScopesConfig("a", "[]"),
			Check:  resource.ComposeAggregateTestCheckFunc(checkAppOAuthScopes(), api.expectUpdates("scopes=[]")),
		},
	)
}

func TestIntegrationAppOAuthScopesCreateEmpty(t *testing.T) {
	newFakeAppOAuthAPI(t)
	runAppOAuthScopesTest(t,
		resource.TestStep{Config: appOAuthScopesConfig("a", "[]"), Check: checkAppOAuthScopes()},
	)
}

func TestIntegrationAppOAuthScopesDrift(t *testing.T) {
	api := newFakeAppOAuthAPI(t)
	restored := func(scopes string, want ...string) resource.TestStep {
		return resource.TestStep{
			Config:           appOAuthScopesConfig("a", scopes),
			ConfigPlanChecks: expectAppOAuthInPlaceUpdate(),
			Check:            api.expectUpdates(want...),
		}
	}

	changed := restored(`["x"]`, "scopes=[x]")
	changed.PreConfig = func() { api.setServerScopes("x", "y") }
	reset := restored(`["x"]`, "scopes=[x]")
	reset.PreConfig = func() { api.setServerScopes() }
	setOnServer := restored("[]", "scopes=[]")
	setOnServer.PreConfig = func() { api.setServerScopes("y") }

	runAppOAuthScopesTest(t,
		resource.TestStep{Config: appOAuthScopesConfig("a", `["x"]`)},
		changed,
		reset,
		restored("[]", "scopes=[]"),
		setOnServer,
	)
}

func TestIntegrationAppOAuthScopesImport(t *testing.T) {
	for _, tt := range []struct {
		name, config string
	}{
		{"with scopes", appOAuthScopesConfig("a", `["x", "y"]`)},
		{"without scopes", appOAuthScopesConfig("a", "")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			newFakeAppOAuthAPI(t)
			runAppOAuthScopesTest(t,
				resource.TestStep{Config: tt.config},
				resource.TestStep{
					ResourceName:            appOAuthTestResource,
					ImportState:             true,
					ImportStateVerify:       true,
					ImportStateVerifyIgnore: []string{"client_secret"}, // the API never returns it
				},
			)
		})
	}
}

// An environment that can't edit scopes must give an error, not a false success, and state
// must hold what was really saved.
func TestIntegrationAppOAuthScopesEditingUnsupported(t *testing.T) {
	hint := regexp.MustCompile(`may\s+not\s+support\s+editing\s+the\s+scopes`)

	for _, tt := range []struct {
		name, scopes string
	}{
		{"change", `["x", "y"]`},
		{"removal", ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			api := newFakeAppOAuthAPI(t)
			api.scopeEditing = false
			runAppOAuthScopesTest(t,
				resource.TestStep{Config: appOAuthScopesConfig("a", `["x"]`)},
				// Refused with 422.
				resource.TestStep{Config: appOAuthScopesConfig("a", tt.scopes), ExpectError: hint},
				// Name saved, scopes ignored.
				resource.TestStep{Config: appOAuthScopesConfig("b", tt.scopes), ExpectError: hint},
				// State has the new name and the old scopes, so this config is already applied.
				resource.TestStep{
					Config: appOAuthScopesConfig("b", `["x"]`),
					ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
						plancheck.ExpectEmptyPlan(),
					}},
					Check: resource.ComposeAggregateTestCheckFunc(
						checkAppOAuthScopes("x"),
						resource.TestCheckResourceAttr(appOAuthTestResource, "name", "b"),
					),
				},
			)
		})
	}
}

// A version without custom scopes ignores them at creation. The error must say so, and not
// blame editing an existing provider.
func TestIntegrationAppOAuthScopesCreateUnsupported(t *testing.T) {
	api := newFakeAppOAuthAPI(t)
	api.dropCreateScopes = true
	runAppOAuthScopesTest(t,
		resource.TestStep{
			Config:      appOAuthScopesConfig("a", `["x"]`),
			ExpectError: regexp.MustCompile(`may\s+not\s+support\s+custom\s+scopes`),
		},
		// Following the hint works.
		resource.TestStep{
			Config: appOAuthScopesConfig("a", ""),
			Check:  checkAppOAuthNoScopes,
		},
	)
}

// Adding an empty set to a config without scopes needs an edit too, so it must also fail here.
func TestIntegrationAppOAuthScopesEmptyEditingUnsupported(t *testing.T) {
	api := newFakeAppOAuthAPI(t)
	api.scopeEditing = false
	runAppOAuthScopesTest(t,
		resource.TestStep{Config: appOAuthScopesConfig("a", "")},
		resource.TestStep{
			PreConfig:   func() { api.setServerScopes("x") },
			Config:      appOAuthScopesConfig("a", "[]"),
			ExpectError: regexp.MustCompile(`may\s+not\s+support\s+editing\s+the\s+scopes`),
		},
		resource.TestStep{
			Config:           appOAuthScopesConfig("a", ""),
			ConfigPlanChecks: expectAppOAuthEmptyPlan(),
			Check:            checkAppOAuthNoScopes,
		},
	)
}

func TestIntegrationAppOAuthScopesValidation(t *testing.T) {
	newFakeAppOAuthAPI(t)
	var steps []resource.TestStep
	for _, scopes := range []string{`[""]`, `["x y"]`, `[" x"]`} {
		steps = append(steps, resource.TestStep{
			Config:      appOAuthScopesConfig("a", scopes),
			ExpectError: regexp.MustCompile(`must not be empty or contain\s+whitespace`),
		})
	}
	steps = append(steps, resource.TestStep{
		Config:      appOAuthScopesConfig("a", `[null]`),
		ExpectError: regexp.MustCompile(`(?i)null`),
	})
	runAppOAuthScopesTest(t, steps...)
}
