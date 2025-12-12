# Terraform Provider Avassa

_This is an early prototype version. There is a risk for breaking changes._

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
  api_url    = "<api-url>"
  auth_token = "<token>"
}
```
or set `AVASSA_API_URL=<url>` _and_ `AVASSA_AUTH_TOKEN=<token>` with
```terraform
provider "avassa" {}
```

### Profile-based Configuration

Uses `supctl` profiles or manually created configuration files in `~/.config/supctl/profiles/`.

```terraform
provider "avassa" {
  profile = "my-profile"
}
```
or set `AVASSA_PROFILE=<profile>` with
```terraform
provider "avassa" {}
```

## Development with go environment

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

Build:
```shell
make build
```

## CI using dagger.io

Run unit tests:
```shell
dagger call test
```

Generate documentation:

```shell
dagger call generate directory --path=/src/docs export --path=./dist
```

Build:
```shell
dagger call build export --path=./bin/terraform-provider-avassa

```
