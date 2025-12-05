# Common Helper Utilities

This package hosts helper utilities that are genuinely shared across multiple
resources and data sources. Keep the surface area small and scoped to
cross-cutting concerns so resource files remain the primary location for
resource-specific logic.

## Available Modules

- `types.go` – Immutable attribute maps and API model structs reused when
  converting between API payloads and Terraform state.
- `conversions.go` – Helper functions for translating API arrays into
  `types.List` values using the shared attribute definitions.
- `etag.go` – Thin wrapper around Terraform private state storage for
  optimistic concurrency tokens, with associated tests in `etag_test.go`.

## Usage Guidelines

1. Promote a helper into `common` only when at least two resources (or data
   sources) require the behaviour.
2. Keep functions focused on generic conversion or plumbing logic. Business
   rules tied to a specific resource belong in that resource file.
3. Prefer returning Terraform `types.Value` instances together with associated
   diagnostics instead of panicking or swallowing errors.
4. Update this document whenever a new helper category is introduced so future
   contributors understand the expected layout.
