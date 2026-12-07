data "avassa_assigned_site_profile" "example" {
  tenant = "my-tenant"
  name   = "weekend-upgrades"
}

output "assigned_site_profile_name" {
  value = data.avassa_assigned_site_profile.example.name
}
