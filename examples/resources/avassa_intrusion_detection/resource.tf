resource "avassa_intrusion_detection" "example" {
  enabled              = true
  failure_window       = "10m"
  alert_threshold      = 10
  rate_limit_enabled   = true
  rate_limit_threshold = 20
}
