data "avassa_userpass_settings" "example" {}

output "password_min_length" {
  value = data.avassa_userpass_settings.example.password_min_length
}
