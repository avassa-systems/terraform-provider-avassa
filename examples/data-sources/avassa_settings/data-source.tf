data "avassa_settings" "example" {}

output "enable_unclaimed" {
  value = data.avassa_settings.example.enable_unclaimed
}
