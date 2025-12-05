# Terraform Provider Avassa

Terraform provider for managing [Avassa](https://www.avassa.io/) resources.

## Requirements

- [Go](https://golang.org/doc/install) 1.24 or newer
- [Terraform](https://developer.hashicorp.com/terraform/downloads) 1.11 or newer

## Installation

Build and install the provider locally:

```shell
make install
```

## Configuration

### Direct Configuration

```terraform
provider "avassa" {
  api_url    = "https://api.example.avassa.cloud"
  auth_token = var.avassa_auth_token
}
```

### Profile-based Configuration

Uses `supctl` profiles or manually created configuration files in `~/.config/supctl/profiles/`.

```terraform
provider "avassa" {
  profile = "my-profile"
}
```

## Resources

- `avassa_assigned_site`
- `avassa_system_settings`
- `avassa_system_site`
- `avassa_system_site_profile`
- `avassa_tenant`
- `avassa_userpass`

## Data Sources

- `avassa_system_settings`
- `avassa_system_site`
- `avassa_tenant`

## Development

Run unit tests:

```shell
make test
```

Run acceptance tests (requires `AVASSA_API_URL` and `AVASSA_AUTH_TOKEN` or `AVASSA_PROFILE`):

```shell
make testacc
```

Generate documentation:

```shell
make generate
```

