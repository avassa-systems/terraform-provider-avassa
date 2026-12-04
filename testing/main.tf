terraform {
  required_providers {
    avassa = {
      source  = "avassa-systems/avassa"
      version = ">= 0.0.2"
    }
    external = {
      source = "hashicorp/external"
    }
  }
}

# ── Default provider (site-provider level) ───────────────────────────────────
# Credentials come from AVASSA_PROFILE env var (set to t8 for this project).

provider "avassa" {}

# ── Userpass settings (singleton) ────────────────────────────────────────────

resource "avassa_userpass_settings" "example" {
  password_min_length           = 14
  allowed_failed_login_attempts = 5
}

# ── Userpass (user account) ───────────────────────────────────────────────────

resource "avassa_userpass" "example" {
  name     = "tf-test-user@example.com"
  fullname = "TF Test User"
  password = "Initial-Passw0rd!"
}

# ── ACME services ─────────────────────────────────────────────────────────────

# Skipped: HTTP 500 on GET — server-side issue, not provider bug.
# resource "avassa_acme_services" "example" {
#   name          = "example-acme"
#   directory_url = "https://acme-v02.api.letsencrypt.org/directory"
#   contact_email = "admin@example.com"
# }

# ── Entity ────────────────────────────────────────────────────────────────────

resource "avassa_entity" "example" {
  name = "tf-test-entity"
}

# ── Site ──────────────────────────────────────────────────────────────────────

resource "avassa_site" "example" {
  name             = "example-site"
  descriptive_name = "Example site"
  type             = "edge"
  topology = {
    parent_site = "control-tower"
  }
}

# ── Tenant ────────────────────────────────────────────────────────────────────

resource "avassa_tenant" "example" {
  name             = "example-tenant"
  descriptive_name = "Example tenant"
  kind             = "application-owner"
  policies         = ["app-owner-tenant"]
}

# ── Resource profile ─────────────────────────────────────────────────────────

resource "avassa_resource_profile" "example" {
  name = "example-resource-profile"

  memory = {
    memory_limit = "4 GiB"
  }

  cpus = {
    cpus_limit = 2
  }
}

# ── AppRole ───────────────────────────────────────────────────────────────────

resource "avassa_approle" "example" {
  name = "example-approle"
}

# ── Site profile ──────────────────────────────────────────────────────────────

resource "avassa_site_profile" "example" {
  name = "example-site-profile"
}

# ── Assigned site ─────────────────────────────────────────────────────────────

resource "avassa_assigned_site" "example" {
  name   = avassa_site.example.name
  tenant = avassa_tenant.example.name
}

# ── Assigned site settings ────────────────────────────────────────────────────

# Skipped: HTTP 403 — requires tenant-scoped auth token.
# resource "avassa_assigned_site_settings" "example" {
#   tenant        = avassa_tenant.example.name
#   assigned_site = avassa_assigned_site.example.name
# }

# ── Transit key ──────────────────────────────────────────────────────────────

resource "avassa_transit_key" "example" {
  name             = "example-transit-key"
  deletion_allowed = true
}

# ── Transform role ───────────────────────────────────────────────────────────

resource "avassa_transform_role" "example" {
  name = "example-transform-role"
}

# ── Kubernetes auth ───────────────────────────────────────────────────────────

# Skipped: HTTP 500 from API on POST — server-side bug. See bugs.md.
# resource "avassa_kubernetes" "example" {
#   name = "example-kubernetes"
#   host = "https://kubernetes.example.com"
# }

# ── Kubernetes role ───────────────────────────────────────────────────────────
# Skipped: HTTP 400 "internal error" on POST — may be caused by removing
# valid_issuers from the kubernetes backend. See todo.md for investigation notes.
# resource "avassa_kubernetes_role" "example" {
#   kubernetes                       = avassa_kubernetes.example.name
#   name                             = "example-kubernetes-role"
#   bound_service_account_names      = ["default"]
#   bound_service_account_namespaces = ["default"]
# }

# ── SPIFFE authenticator ──────────────────────────────────────────────────────

resource "avassa_spiffe" "example" {
  name     = "example-com"
  jwks_uri = "https://example.com/.well-known/jwks.json"

  spiffe_id_patterns = [
    {
      name = "example-pattern"
    }
  ]
}

# ── OIDC settings (singleton) ────────────────────────────────────────────────

resource "avassa_oidc_settings" "example" {}

# ── SPIFFE settings (singleton) ──────────────────────────────────────────────

resource "avassa_spiffe_settings" "example" {
  jwt_issuer = "https://example.com"
}

# ── Token tenant settings (singleton) ────────────────────────────────────────
# Skipped: API normalizes durations ("24h" → "1d") causing "inconsistent result"
# after apply. Needs ava_duration custom type with normalization. See todo.md.
# resource "avassa_token_tenant_settings" "example" { }

# ── Intrusion detection (singleton) ──────────────────────────────────────────

resource "avassa_intrusion_detection" "example" {}

# ── JWT auth ──────────────────────────────────────────────────────────────────

resource "avassa_jwt_auth" "example" {
  name          = "example-jwt"
  discovery_url = "https://gitlab.com"
}

# ── JWT auth role ─────────────────────────────────────────────────────────────

resource "avassa_jwt_auth_role" "example" {
  jwt  = avassa_jwt_auth.example.name
  name = "example-jwt-role"
}

# ══════════════════════════════════════════════════════════════════════════════
# Tenant-scoped resources — require provider = avassa.tenant
#
# To enable these, obtain a root token for the tenant:
#   TF_VAR_tenant_token=$(./get-tenant-token.sh example-tenant) terraform plan
#
# The token is created by POSTing to:
#   POST /v1/state/strongbox/token/create-root {"name": "example-tenant"}
# ══════════════════════════════════════════════════════════════════════════════

# variable "tenant_token" {
#   type        = string
#   default     = null
#   sensitive   = true
#   description = "Root token for example-tenant. Obtain with: ./get-tenant-token.sh example-tenant"
# }

# provider "avassa" {
#   alias      = "tenant"
#   api_url    = "https://api.t8.bi3.avassa.dev"
#   auth_token = var.tenant_token
# }

# # ── DNS (per-tenant) ──────────────────────────────────────────────────────────

# resource "avassa_dns" "example" {
#   provider = avassa.tenant
#   tenant   = avassa_tenant.example.name

#   zones = [
#     {
#       name    = "example-zone"
#       domain  = "example.internal"
#       servers = ["192.168.1.53"]
#     }
#   ]
# }

# # ── Policy (per-tenant) ───────────────────────────────────────────────────────

# resource "avassa_policy" "example" {
#   provider = avassa.tenant
#   tenant   = avassa_tenant.example.name
#   name     = "example-policy"
# }

# # ── Assigned site profile (per-tenant) ────────────────────────────────────────

# resource "avassa_assigned_site_profile" "example" {
#   provider = avassa.tenant
#   tenant   = avassa_tenant.example.name
#   name     = "example-assigned-site-profile"
# }

# # ── Tenant resource profile ───────────────────────────────────────────────────

# resource "avassa_tenant_resource_profile" "example" {
#   provider = avassa.tenant
#   tenant   = avassa_tenant.example.name
#   name     = "example-tenant-resource-profile"
# }

# # ── Remote registry (per-tenant) ──────────────────────────────────────────────

# resource "avassa_remote_registry" "example" {
#   provider = avassa.tenant
#   tenant   = avassa_tenant.example.name
#   address  = "registry.example.com"
# }

# # ── Volga infra (per-tenant) ──────────────────────────────────────────────────

# resource "avassa_volga_infra" "example" {
#   provider = avassa.tenant
#   tenant   = avassa_tenant.example.name
#   name     = "example-volga-infra"
#   format   = "json"
# }

# # ── Volga webhook (per-tenant) ────────────────────────────────────────────────

# resource "avassa_volga_webhook" "example" {
#   provider = avassa.tenant
#   tenant   = avassa_tenant.example.name
#   name     = "example-volga-webhook"
#   topics   = ["example-volga-infra"]
#   url     = "https://webhook.example.com/receiver"
#   data    = "{}"
#   site_placement = {
#     all_sites = true
#   }
# }
