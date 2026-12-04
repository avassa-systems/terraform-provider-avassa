resource "avassa_oidc_service" "example" {
  name          = "my-oidc"
  discovery_url = "https://accounts.example.com/.well-known/openid-configuration"
  client_id     = "my-client-id"
  client_secret = "my-client-secret"
  enable_pkce   = true
}
