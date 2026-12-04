data "avassa_spiffe_settings" "example" {}

output "jwt_issuer" {
  value = data.avassa_spiffe_settings.example.jwt_issuer
}
