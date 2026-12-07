provider "avassa" {
  alias      = "tenant"
  api_url    = "https://avassa.example.com"
  auth_token = "<tenant-root-token>"
}

resource "avassa_volga_webhook" "example" {
  provider = avassa.tenant
  tenant   = "example-tenant"
  name     = "my-webhook"
  url      = "https://webhook.example.com/events"
  data     = "{\"event\": \"{{.}}\"}}"

  site_placement = {
    all_sites = true
  }
}
