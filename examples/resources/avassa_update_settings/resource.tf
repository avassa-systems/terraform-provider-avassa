resource "avassa_update_settings" "example" {
  registry = {
    address = "registry.example.com"
  }
  check = {
    interval = "24h"
  }
}
