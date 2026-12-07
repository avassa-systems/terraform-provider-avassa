data "avassa_oidc_service" "example" {
  name = "my-oidc"
}

output "oidc_discovery_url" {
  value = data.avassa_oidc_service.example.discovery_url
}
