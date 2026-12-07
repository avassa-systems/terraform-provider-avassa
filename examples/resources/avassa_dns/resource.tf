provider "avassa" {
  alias      = "tenant"
  api_url    = "https://avassa.example.com"
  auth_token = "<tenant-root-token>"
}

resource "avassa_dns" "example" {
  provider = avassa.tenant
  tenant   = "example-tenant"

  zones = [
    {
      name    = "internal"
      domain  = "internal.example.com"
      servers = ["10.0.0.1", "10.0.0.2"]
    }
  ]
}
