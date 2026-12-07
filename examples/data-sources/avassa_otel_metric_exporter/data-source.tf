data "avassa_otel_metric_exporter" "example" {
  tenant = "my-tenant"
  name   = "metrics"
}

output "otel_metric_exporter_sources" {
  value = data.avassa_otel_metric_exporter.example.sources
}
