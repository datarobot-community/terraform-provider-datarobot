resource "datarobot_app_oauth" "example" {
  name          = "An example OAuth app"
  type          = "box"
  client_id     = "example-client-id"
  client_secret = "example-client-secret"

  # Optional: replaces the default scopes of the provider type
  scopes = ["root_readonly", "manage_webhook"]
}
