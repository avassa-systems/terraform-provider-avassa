resource "avassa_jwt_auth_role" "example" {
  jwt             = avassa_jwt_auth.example.name
  name            = "deploy"
  bound_audiences = ["avassa"]
  user_claim      = "sub"
  token_policies  = ["deployer"]
  token_ttl       = "15m"
}
