#!/usr/bin/env bash
# run.sh — Full lifecycle test for avassa_transit_key
#
# Tests: create → update → refresh → import → delete
#
# Prerequisites:
#   - A supctl profile named "t2" must exist and be authenticated
#     (or set AVASSA_AUTH_TOKEN + AVASSA_API_URL env vars)
#   - The provider binary must be built:
#       cd /workspaces/terraform-provider-avassa && go build -o terraform-provider-avassa .
#   - dev.tfrc must point to the provider binary directory
#
# Usage:
#   ./run.sh [--profile <profile>] [--tfrc <path>]
#
# Options:
#   --profile <name>   supctl profile name (default: t2)
#   --tfrc <path>      path to dev.tfrc (default: /workspaces/terraform-provider-avassa/dev.tfrc)

set -euo pipefail

PROFILE="t2"
TFRC="/workspaces/terraform-provider-avassa/dev.tfrc"

while [[ $# -gt 0 ]]; do
    case "$1" in
        --profile) PROFILE="$2"; shift 2 ;;
        --tfrc)    TFRC="$2";    shift 2 ;;
        *) echo "Unknown option: $1"; exit 1 ;;
    esac
done

export TF_CLI_CONFIG_FILE="$TFRC"
TF="terraform"
PASS=0
FAIL=0

ok()   { echo "  PASS: $*"; PASS=$((PASS+1)); }
fail() { echo "  FAIL: $*"; FAIL=$((FAIL+1)); }
step() { echo; echo "── $* ──────────────────────────────────────"; }

# Patch profile in main.tf if a non-default profile was specified
if [[ "$PROFILE" != "t2" ]]; then
    sed -i "s/profile = \"t2\"/profile = \"$PROFILE\"/" main.tf
fi

# Clean any leftover state
rm -f terraform.tfstate terraform.tfstate.backup

step "Init"
$TF init -no-color -upgrade >/dev/null 2>&1 && ok "terraform init" || { fail "terraform init"; exit 1; }

step "Step 1: Create"
if $TF apply -auto-approve -no-color 2>&1 | tee /tmp/tf-create.log | grep -q "1 added"; then
    ok "resource created"
else
    fail "resource not created"
    cat /tmp/tf-create.log
    exit 1
fi

step "Step 2: Update (allow_plaintext_backup = true)"
if $TF apply -auto-approve -no-color -var='allow_plaintext_backup=true' 2>&1 | tee /tmp/tf-update.log | grep -q "1 changed"; then
    ok "resource updated"
else
    fail "resource not updated"
    cat /tmp/tf-update.log
    exit 1
fi

step "Step 3: Refresh (state matches API)"
REFRESH_OUT=$($TF plan -refresh-only -no-color -var='allow_plaintext_backup=true' 2>&1)
if echo "$REFRESH_OUT" | grep -q "No changes"; then
    ok "state matches API (no drift)"
else
    fail "state drift detected"
    echo "$REFRESH_OUT"
    exit 1
fi

step "Step 4: Import"
$TF state rm avassa_transit_key.test -no-color >/dev/null 2>&1
if $TF import -no-color avassa_transit_key.test lifecycle-test-key 2>&1 | grep -q "Import successful"; then
    ok "resource imported"
else
    fail "import failed"
    exit 1
fi

step "Step 5: Delete"
if $TF destroy -auto-approve -no-color -var='allow_plaintext_backup=true' 2>&1 | tee /tmp/tf-destroy.log | grep -q "1 destroyed"; then
    ok "resource destroyed"
else
    fail "destroy failed"
    cat /tmp/tf-destroy.log
    exit 1
fi

echo
echo "────────────────────────────────────────"
echo "Results: $PASS passed, $FAIL failed"
[[ $FAIL -eq 0 ]]
