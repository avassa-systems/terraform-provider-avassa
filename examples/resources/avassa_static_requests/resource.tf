resource "avassa_static_requests" "example" {
  acme_service = "my-acme-service"
  name         = "web"
  names        = ["www.example.com"]
  vault        = "my-vault"
  secret       = "web-certificate"
}
