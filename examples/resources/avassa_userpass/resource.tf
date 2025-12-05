provider "avassa" {}

resource "avassa_userpass" "example" {
  name     = "user@example.com"
  fullname = "Example User"
  # password             = "SecretPassword123"
  password_wo             = "SecretPassword123"
  password_wo_version     = 1
  password_min_length     = 12
  enforce_password_policy = true

  metadata = {
    role = "user"
  }

  token_ttl = "1d"

  distribute = {
    to = "inherit"
    # sites = ["site-1", "site-2"]
    # deployments = ["deployment-1", "deployment-2"]
  }
}
