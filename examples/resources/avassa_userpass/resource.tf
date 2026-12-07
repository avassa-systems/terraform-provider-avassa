resource "avassa_userpass" "example" {
  name                    = "user@example.com"
  fullname                = "Example User"
  password                = var.initial_password
  password_min_length     = 12
  enforce_password_policy = true

  metadata = {
    role = "user"
  }

  token_ttl = "1d"

  distribute = {
    to = "inherit"
  }
}

variable "initial_password" {
  type      = string
  sensitive = true
}
