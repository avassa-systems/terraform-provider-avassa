resource "avassa_system_site" "example" {
  name = "my-site"
}

resource "avassa_tenant" "example" {
  name     = "my-tenant"
  kind     = "application-owner"
  policies = ["user"]
}

resource "avassa_assigned_site" "example" {
  site   = avassa_system_site.example.name
  tenant = avassa_tenant.example.name
}
