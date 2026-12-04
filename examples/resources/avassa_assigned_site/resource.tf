resource "avassa_site" "example" {
  name = "my-site"
  type = "edge"
  topology = {
    parent_site = "my-parent-site"
  }
}

resource "avassa_tenant" "example" {
  name     = "my-tenant"
  kind     = "application-owner"
  policies = ["user"]
}

resource "avassa_assigned_site" "example" {
  name   = avassa_site.example.name
  tenant = avassa_tenant.example.name
}
