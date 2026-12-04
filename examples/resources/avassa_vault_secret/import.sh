#!/usr/bin/env bash
# Import an existing vault secret.
# The import identifier is the vault name and the secret name separated by a slash.
terraform import avassa_vault_secret.example my-vault/my-secret
