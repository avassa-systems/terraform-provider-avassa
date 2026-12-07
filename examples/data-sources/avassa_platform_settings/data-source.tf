data "avassa_platform_settings" "example" {}

output "quic_enabled" {
  value = data.avassa_platform_settings.example.quic_enabled
}
