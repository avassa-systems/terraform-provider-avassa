data "avassa_update_settings" "example" {}

output "update_registry_address" {
  value = data.avassa_update_settings.example.registry.address
}
