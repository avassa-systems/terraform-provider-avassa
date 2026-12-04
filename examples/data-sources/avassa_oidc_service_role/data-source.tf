data "avassa_oidc_service_role" "example" {
  oidc_service = "my-oidc"
  name         = "my-role"
}

output "oidc_service_role_name" {
  value = data.avassa_oidc_service_role.example.name
}
