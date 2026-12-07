data "avassa_ui_customization" "example" {
  tenant = "my-tenant"
}

output "ui_title" {
  value = data.avassa_ui_customization.example.title.text
}
