data "avassa_otel_log_exporter" "example" {
  tenant = "my-tenant"
  name   = "container-logs"
}

output "otel_log_exporter_base_url" {
  value = data.avassa_otel_log_exporter.example.base_url
}
