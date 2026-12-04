resource "avassa_acme_services" "example" {
  name          = "example-acme"
  directory_url = "https://acme-v02.api.letsencrypt.org/directory"
  contact_email = "admin@example.com"
}
