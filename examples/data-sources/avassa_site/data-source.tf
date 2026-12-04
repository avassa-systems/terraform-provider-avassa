data "avassa_site" "example" {
  name = "my-site"
}

output "site_type" {
  value = data.avassa_site.example.type
}
