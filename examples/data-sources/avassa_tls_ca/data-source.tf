data "avassa_tls_ca" "example" {
  name = "my-tls-ca"
}

output "tls_ca_name" {
  value = data.avassa_tls_ca.example.name
}
