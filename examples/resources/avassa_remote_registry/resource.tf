provider "avassa" {
  alias      = "tenant"
  api_url    = "https://avassa.example.com"
  auth_token = "<tenant-root-token>"
}

resource "avassa_remote_registry" "example" {
  provider = avassa.tenant
  tenant   = "example-tenant"
  address  = "registry.example.com"
}
