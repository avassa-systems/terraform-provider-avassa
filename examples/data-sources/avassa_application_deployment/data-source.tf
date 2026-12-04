data "avassa_application_deployment" "example" {
  tenant = "my-tenant"
  name   = "my-app-deployment"
}

output "application_deployment_application" {
  value = data.avassa_application_deployment.example.application
}
