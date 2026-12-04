data "avassa_oidc_settings" "example" {}

output "oidc_default_service" {
  value = data.avassa_oidc_settings.example.default_service
}
