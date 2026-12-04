resource "avassa_jwt_issuer_role" "example" {
  jwt_issuer        = avassa_jwt_issuer.example.name
  name              = "service"
  allowed_audiences = ["my-service"]
  default_audiences = ["my-service"]
  max_ttl           = "1h"
}
