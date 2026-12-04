data "avassa_system_settings" "example" {}

output "system_volumes" {
  value = data.avassa_system_settings.example.resource_defaults.system_volumes
}
