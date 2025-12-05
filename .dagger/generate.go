package main

import (
	"dagger/terraform-provider-avassa/internal/dagger"
)

// Runs go generate on the source code.
func (m *TerraformProviderAvassa) Generate() *dagger.Container {
	// Get terraform binary from hashicorp/terraform image
	terraformCli := dag.Container().
		From("hashicorp/terraform:latest").
		File("/bin/terraform")

	return m.base().
		WithFile("/usr/local/bin/terraform", terraformCli).
		WithExec([]string{"chmod", "+x", "/usr/local/bin/terraform"}).
		WithExec([]string{"go", "generate", "./..."})
}
