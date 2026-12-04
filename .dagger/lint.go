package main

import (
	"dagger/terraform-provider-avassa/internal/dagger"
)

// Run golangci-lint on the source code.
func (m *TerraformProviderAvassa) Lint() *dagger.Container {
	return dag.Container().
		From("golangci/golangci-lint:v2.15-alpine").
		WithMountedDirectory("/src", m.Source).
		WithWorkdir("/src").
		WithExec([]string{"golangci-lint", "run", "-v"})
}
