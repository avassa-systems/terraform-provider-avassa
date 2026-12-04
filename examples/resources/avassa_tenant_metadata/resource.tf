resource "avassa_tenant_metadata" "example" {
  tenant = "my-tenant"
  metadata = {
    cost_center = "1234"
  }
}
