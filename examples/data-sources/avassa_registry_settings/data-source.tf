data "avassa_registry_settings" "example" {
  tenant = "my-tenant"
}

output "default_remote_registry" {
  value = data.avassa_registry_settings.example.default_remote_registry
}
