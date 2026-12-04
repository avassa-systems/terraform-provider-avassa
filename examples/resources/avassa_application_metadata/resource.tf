resource "avassa_application_metadata" "example" {
  tenant      = "my-tenant"
  application = "my-app"
  metadata = {
    owner = "team-edge"
  }
}
