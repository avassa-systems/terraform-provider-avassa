data "avassa_jwt_issuer" "example" {
  name = "my-issuer"
}

output "jwt_issuer_signing_key" {
  value = data.avassa_jwt_issuer.example.signing_key
}
