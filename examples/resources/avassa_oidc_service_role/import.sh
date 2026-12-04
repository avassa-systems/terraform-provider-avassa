#!/usr/bin/env bash
# Import an OIDC service role.
# The import identifier is the OIDC service name and the role name separated by a slash.
terraform import avassa_oidc_service_role.example my-oidc-service/my-role
