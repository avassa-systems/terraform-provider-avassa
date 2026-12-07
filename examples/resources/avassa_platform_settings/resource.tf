resource "avassa_platform_settings" "example" {
  quic_enabled = true
  tcp_enabled  = true

  tenant_registry_addresses = {
    allow_private_networks = false
  }
}
