data "avassa_tenant" "example" {
  name = "acme"
}

output "tenant_kind" {
  value = data.avassa_tenant.example.kind
}
