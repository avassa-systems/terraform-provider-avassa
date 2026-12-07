# Reads a vault secret without storing its values in the Terraform state or
# plan (requires Terraform 1.10 or later). Ephemeral values can only be used
# in ephemeral contexts, such as write-only arguments and provider
# configuration.
ephemeral "avassa_vault_secret" "source" {
  vault = "my-vault"
  name  = "my-secret"
}

# Copy the secret to another vault without it ever touching the state.
resource "avassa_vault_secret" "copy" {
  vault           = "other-vault"
  name            = "my-secret"
  data_wo         = ephemeral.avassa_vault_secret.source.data
  data_wo_version = 1
}
