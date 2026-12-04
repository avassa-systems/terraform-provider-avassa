resource "avassa_ui_customization" "example" {
  tenant = "my-tenant"
  title = {
    text = "My Platform"
  }
  logo = {
    url = "https://example.com/logo.svg"
  }
}
