data "avassa_token_tenant_settings" "example" {}

output "default_ttl" {
  value = data.avassa_token_tenant_settings.example.default_ttl
}
