package main

import (
	"dagger/terraform-provider-avassa/internal/dagger"
)

func (m *TerraformProviderAvassa) withTerraform() *dagger.Container {
	terraformCli := dag.Container().
		From("hashicorp/terraform:latest").
		File("/bin/terraform")

	return m.base().
		WithFile("/usr/local/bin/terraform", terraformCli, dagger.ContainerWithFileOpts{
			Permissions: 0755,
		})
}

// Runs go generate on the source code.
func (m *TerraformProviderAvassa) Generate() *dagger.Container {
	return m.withTerraform().
		WithWorkdir("/src/tools").
		WithExec([]string{"go", "generate", "./..."})
}

// Checks if the generated documentation is up to date.
func (m *TerraformProviderAvassa) DiffDocs() *dagger.Container {
	return m.Generate().
		WithExec([]string{"sh", "-c", "git diff --compact-summary --exit-code || (echo 'Unexpected difference in directories after code generation. Run go generate ./... command and commit.'; exit 1)"})
}
