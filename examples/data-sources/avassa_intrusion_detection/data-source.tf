data "avassa_intrusion_detection" "example" {}

output "intrusion_detection_enabled" {
  value = data.avassa_intrusion_detection.example.enabled
}
