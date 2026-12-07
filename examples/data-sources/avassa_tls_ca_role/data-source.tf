data "avassa_tls_ca_role" "example" {
  ca   = "my-tls-ca"
  name = "my-role"
}

output "tls_ca_role_name" {
  value = data.avassa_tls_ca_role.example.name
}
