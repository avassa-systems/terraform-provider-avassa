resource "avassa_telemetry_settings" "example" {
  receiver = {
    otlp           = true
    address        = "otel-collector.example.com"
    port           = 4317
    server_ca_cert = var.otel_ca_cert
  }
}

variable "otel_ca_cert" {
  type        = string
  description = "PEM encoded CA certificate of the OpenTelemetry collector."
}
