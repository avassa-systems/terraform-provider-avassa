data "avassa_acme_services" "example" {
  name = "example-acme"
}

output "acme_directory_url" {
  value = data.avassa_acme_services.example.directory_url
}
