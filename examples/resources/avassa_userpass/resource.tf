resource "avassa_userpass" "example" {
  name     = "user@example.com"
  fullname = "Example User"
  # The password is sent to Avassa but never stored in the Terraform state
  # (requires Terraform 1.11 or later). Increment password_wo_version to
  # send a new password. Use `password` instead to keep it in the state.
  password_wo             = var.initial_password
  password_wo_version     = 1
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
  ephemeral = true
}
