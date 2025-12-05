package main

import (
	"dagger/terraform-provider-avassa/internal/dagger"
)

// Runs unit tests.
func (m *TerraformProviderAvassa) Test() *dagger.Container {
	return m.base().
		WithExec([]string{"go", "test", "-v", "-cover", "./..."})
}
