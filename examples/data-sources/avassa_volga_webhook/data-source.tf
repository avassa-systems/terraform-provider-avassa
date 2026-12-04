data "avassa_volga_webhook" "example" {
  tenant = "example-tenant"
  name   = "my-webhook"
}

output "volga_webhook_url" {
  value = data.avassa_volga_webhook.example.url
}
