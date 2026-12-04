data "avassa_assigned_site" "example" {
  name   = "my-site"
  tenant = "my-tenant"
}

output "assigned_site_name" {
  value = data.avassa_assigned_site.example.name
}
