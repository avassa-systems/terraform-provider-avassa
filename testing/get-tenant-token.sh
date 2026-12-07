#!/usr/bin/env bash
# get-tenant-token.sh <tenant-name>
# Creates (or re-creates) a root token for the given tenant using the t2 supctl profile.
# Usage:
#   TF_VAR_tenant_token=$(./get-tenant-token.sh example-tenant) terraform apply
#
# The token is a long-lived root token for the tenant that can be used to manage
# tenant-scoped resources (policy, tenant_site_profile, tenant_resource_profile, etc.).

set -euo pipefail

TENANT="${1:?Usage: $0 <tenant-name>}"

PROFILE_DIR="${HOME}/.config/supctl/profiles/t2"

# Use python3 to parse JSON (avoids jq dependency)
TOKEN=$(python3 -c "import json,sys; print(json.load(open('$PROFILE_DIR/user'))['token'])")
CFG=$(python3 -c "import json,sys; c=json.load(open('$PROFILE_DIR/cfg')); print(f\"https://{c['host']}:{c['port']}\")")
HOST_URL="$CFG"

RESPONSE=$(curl -s \
  -X POST \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d "{\"name\": \"$TENANT\"}" \
  "$HOST_URL/v1/state/strongbox/token/create-root")

python3 -c "
import json, sys
d = json.loads(sys.stdin.read())
if 'token' in d:
    print(d['token'])
else:
    errs = d.get('errors', [{}])
    msg = errs[0].get('error-message', 'unknown error') if errs else 'unknown error'
    print(f'Error: {msg}', file=sys.stderr)
    sys.exit(1)
" <<< "$RESPONSE"
