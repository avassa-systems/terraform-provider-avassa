resource "avassa_jwt_issuer" "example" {
  name        = "my-issuer"
  signing_key = "my-transit-key"
  default_ttl = "1h"
}
