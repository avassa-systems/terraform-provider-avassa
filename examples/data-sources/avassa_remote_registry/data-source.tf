data "avassa_remote_registry" "example" {
  tenant  = "example-tenant"
  address = "registry.example.com"
}

output "remote_registry_address" {
  value = data.avassa_remote_registry.example.address
}
