data "avassa_userpass" "example" {
  name = "user@example.com"
}

output "userpass_fullname" {
  value = data.avassa_userpass.example.fullname
}
