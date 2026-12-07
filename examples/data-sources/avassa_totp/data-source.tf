data "avassa_totp" "example" {
  name = "my-totp"
}

output "totp_name" {
  value = data.avassa_totp.example.name
}
