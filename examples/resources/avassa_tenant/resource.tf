provider "avassa" {}

resource "avassa_tenant" "app" {
  name             = "acme"
  descriptive_name = "Acme Inc."
  kind             = "site-provider"
  policies         = ["app-owner-tenant"]
}
