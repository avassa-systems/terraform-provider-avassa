data "avassa_vault_secret" "example" {
  vault = "my-vault"
  name  = "my-secret"
}

output "vault_secret_name" {
  value = data.avassa_vault_secret.example.name
}
