data "avassa_vault_secret" "example" {
  vault = "my-vault"
  name  = "my-secret"
}

output "vault_secret_name" {
  value = data.avassa_vault_secret.example.name
}

# The secret values read by the data source are stored in the Terraform
# state. To read them without storing them, use the ephemeral resource
# `avassa_vault_secret` instead.
output "vault_secret_password" {
  value     = data.avassa_vault_secret.example.data["password"]
  sensitive = true
}
