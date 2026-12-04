data "avassa_static_requests" "example" {
  acme_service = "my-acme-service"
  name         = "web"
}

output "static_request_names" {
  value = data.avassa_static_requests.example.names
}
