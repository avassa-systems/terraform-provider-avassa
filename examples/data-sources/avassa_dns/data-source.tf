data "avassa_dns" "example" {
  tenant = "example-tenant"
}

output "dns_zones" {
  value = data.avassa_dns.example.zones
}
