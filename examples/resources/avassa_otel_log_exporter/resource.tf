resource "avassa_otel_log_exporter" "example" {
  tenant = "my-tenant"
  name   = "container-logs"
  site_placement = {
    all_sites = true
  }
  topic_patterns = ["^system:container-logs:"]
  protocol       = "http-protobuf"
  base_url       = "https://otel-collector.example.com"
}
