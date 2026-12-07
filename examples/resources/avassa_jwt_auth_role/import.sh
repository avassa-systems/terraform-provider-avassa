#!/usr/bin/env bash
# Import a JWT auth role.
# The import identifier is the JWT auth name and the role name separated by a slash.
terraform import avassa_jwt_auth_role.example github-actions/deploy
