data "avassa_spiffe" "example" {
  name = "my-spiffe"
}

output "spiffe_jwks_uri" {
  value = data.avassa_spiffe.example.jwks_uri
}
