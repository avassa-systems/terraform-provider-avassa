data "avassa_assigned_site_defaults" "example" {
  tenant = "my-tenant"
}

output "application_upgrade_windows" {
  value = data.avassa_assigned_site_defaults.example.application_upgrade_windows
}
