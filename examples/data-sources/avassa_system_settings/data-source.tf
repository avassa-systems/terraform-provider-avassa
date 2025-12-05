data "avassa_system_settings" "example" {}

output "system_settings_resource_profile" {
  value = data.avassa_system_settings.example.resource_profile
}
