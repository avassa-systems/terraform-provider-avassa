resource "avassa_otel_metric_exporter" "example" {
  tenant = "my-tenant"
  name   = "metrics"
  site_placement = {
    all_sites = true
  }
  sources  = ["host-metrics", "application-metrics"]
  protocol = "grpc"
  base_url = "https://otel-collector.example.com"
}
