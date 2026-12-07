data "avassa_application" "example" {
  tenant = "my-tenant"
  name   = "my-app"
}

output "application_version" {
  value = data.avassa_application.example.version
}
