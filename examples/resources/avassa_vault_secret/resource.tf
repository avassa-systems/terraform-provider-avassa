resource "avassa_vault_secret" "example" {
  vault = "my-vault"
  name  = "my-secret"
}

# The values in `data` are stored in the Terraform state (marked sensitive),
# so changes made outside Terraform are detected.
resource "avassa_vault_secret" "in_state" {
  vault = "my-vault"
  name  = "db-credentials"
  data = {
    username = "app"
    password = var.db_password
  }
}

# The values in `data_wo` are sent to Avassa but never stored in the
# Terraform state or plan (requires Terraform 1.11 or later). Terraform
# cannot see changes to them: increment `data_wo_version` to send new values.
resource "avassa_vault_secret" "write_only" {
  vault = "my-vault"
  name  = "api-credentials"
  data_wo = {
    token = var.api_token
  }
  data_wo_version = 1
}

variable "db_password" {
  type      = string
  sensitive = true
}

variable "api_token" {
  type      = string
  sensitive = true
  ephemeral = true
}
