resource "avassa_jwt_auth" "example" {
  name          = "github-actions"
  discovery_url = "https://token.actions.githubusercontent.com"
  issuer        = "https://token.actions.githubusercontent.com"
}
