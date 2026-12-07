data "avassa_vault" "example" {
  name = "my-vault"
}

output "vault_name" {
  value = data.avassa_vault.example.name
}
