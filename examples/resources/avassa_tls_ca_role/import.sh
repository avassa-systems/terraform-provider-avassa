#!/usr/bin/env bash
# Import an existing TLS CA role.
# The import identifier is the CA name and the role name separated by a slash.
terraform import avassa_tls_ca_role.example my-ca/my-role
