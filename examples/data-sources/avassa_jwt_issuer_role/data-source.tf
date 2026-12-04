data "avassa_jwt_issuer_role" "example" {
  jwt_issuer = "my-issuer"
  name       = "service"
}

output "jwt_issuer_role_audiences" {
  value = data.avassa_jwt_issuer_role.example.allowed_audiences
}
