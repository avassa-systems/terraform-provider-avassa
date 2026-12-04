resource "avassa_application_deployment" "example" {
  tenant      = "my-tenant"
  name        = "my-app-deployment"
  application = "my-app"

  placement = {
    all_sites = true
  }
}
