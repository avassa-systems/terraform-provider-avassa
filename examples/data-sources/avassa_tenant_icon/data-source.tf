data "avassa_tenant_icon" "example" {
  tenant = "my-tenant"
}

output "tenant_icon_url" {
  value = data.avassa_tenant_icon.example.url
}
