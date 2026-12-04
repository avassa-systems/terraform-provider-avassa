data "avassa_site_metadata" "example" {
  site = "my-site"
}

output "site_metadata" {
  value = data.avassa_site_metadata.example.metadata
}
