data "avassa_tenant_resource_profile" "example" {
  tenant = "example-tenant"
  name   = "my-profile"
}

output "tenant_resource_profile_name" {
  value = data.avassa_tenant_resource_profile.example.name
}
