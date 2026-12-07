resource "avassa_spiffe" "example" {
  name     = "my-spiffe"
  jwks_uri = "https://spiffe.example.com/.well-known/jwks"

  spiffe_id_patterns = [
    {
      name = "workload-pattern"
    }
  ]
}
