package client

type CreateAppOAuthProviderRequest struct {
	Name         string `json:"name"`
	Type         string `json:"type"`
	ClientID     string `json:"clientId"`
	ClientSecret string `json:"clientSecret"`
	// Scopes left out or empty means the default scopes of the provider type.
	Scopes []string `json:"scopes,omitempty"`
}

type UpdateAppOAuthProviderRequest struct {
	Name         string `json:"name,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	// Scopes replaces the custom scopes. Nil leaves them unchanged, and an empty slice
	// resets them to the default scopes of the provider type.
	Scopes *[]string `json:"scopes,omitempty"`
}

type AppOAuthProviderResponse struct {
	ID             string                 `json:"id"`
	Name           string                 `json:"name"`
	OrgID          string                 `json:"orgId"`
	Type           string                 `json:"type"`
	Metadata       map[string]interface{} `json:"metadata,omitempty"`
	ClientID       string                 `json:"clientId"`
	SecureConfigID string                 `json:"secureConfigId"`
	Status         string                 `json:"status"`
	CreatedAt      string                 `json:"createdAt"`
	UpdatedAt      string                 `json:"updatedAt"`
	// CustomScopes holds what requests call "scopes". The API leaves it out when the
	// provider uses the default scopes of its type.
	CustomScopes []string `json:"customScopes,omitempty"`
}
