data "avassa_system_site" "example" {
  name = "stockholm-sergel"
}

output "site_type" {
  value = data.avassa_system_site.example.type
}
