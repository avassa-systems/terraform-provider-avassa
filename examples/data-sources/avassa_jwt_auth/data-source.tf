data "avassa_jwt_auth" "example" {
  name = "github-actions"
}

output "jwt_auth_discovery_url" {
  value = data.avassa_jwt_auth.example.discovery_url
}
