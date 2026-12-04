provider "avassa" {
  alias      = "tenant"
  api_url    = "https://avassa.example.com"
  auth_token = "<tenant-root-token>"
}

resource "avassa_volga_infra" "example" {
  provider = avassa.tenant
  tenant   = "example-tenant"
  name     = "my-infra"
  format   = "string"
}
