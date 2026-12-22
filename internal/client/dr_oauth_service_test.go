package client

import (
	"encoding/json"
	"testing"
)

func TestAppOAuthRequestScopesJSON(t *testing.T) {
	scopes := []string{"a", "b"}
	tests := []struct {
		name string
		body any
		want string
	}{
		{"create without scopes", CreateAppOAuthProviderRequest{}, `{"name":"","type":"","clientId":"","clientSecret":""}`},
		{"create with empty scopes", CreateAppOAuthProviderRequest{Scopes: []string{}}, `{"name":"","type":"","clientId":"","clientSecret":""}`},
		{"create with scopes", CreateAppOAuthProviderRequest{Scopes: scopes}, `{"name":"","type":"","clientId":"","clientSecret":"","scopes":["a","b"]}`},
		{"update without scopes", UpdateAppOAuthProviderRequest{Name: "n"}, `{"name":"n"}`},
		{"update resetting scopes", UpdateAppOAuthProviderRequest{Scopes: &[]string{}}, `{"scopes":[]}`},
		{"update with scopes", UpdateAppOAuthProviderRequest{Scopes: &scopes}, `{"scopes":["a","b"]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := json.Marshal(tt.body)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestAppOAuthResponseCustomScopesJSON(t *testing.T) {
	var resp AppOAuthProviderResponse
	if err := json.Unmarshal([]byte(`{"id":"1","customScopes":["a","b"]}`), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.CustomScopes) != 2 || resp.CustomScopes[0] != "a" || resp.CustomScopes[1] != "b" {
		t.Errorf("unexpected custom scopes: %v", resp.CustomScopes)
	}
}
