data "avassa_application_metadata" "example" {
  tenant      = "my-tenant"
  application = "my-app"
}

output "application_metadata" {
  value = data.avassa_application_metadata.example.metadata
}
