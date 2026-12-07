data "avassa_telemetry_settings" "example" {}

output "telemetry_receiver_address" {
  value = data.avassa_telemetry_settings.example.receiver.address
}
