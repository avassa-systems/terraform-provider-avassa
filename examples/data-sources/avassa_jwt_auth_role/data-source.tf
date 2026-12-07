data "avassa_jwt_auth_role" "example" {
  jwt  = "github-actions"
  name = "deploy"
}

output "jwt_auth_role_policies" {
  value = data.avassa_jwt_auth_role.example.token_policies
}
