data "avassa_tenant_metadata" "example" {
  tenant = "my-tenant"
}

output "tenant_metadata" {
  value = data.avassa_tenant_metadata.example.metadata
}
