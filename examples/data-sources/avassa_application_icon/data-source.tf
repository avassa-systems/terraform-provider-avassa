data "avassa_application_icon" "example" {
  tenant      = "my-tenant"
  application = "my-app"
}

output "application_icon_url" {
  value = data.avassa_application_icon.example.url
}
