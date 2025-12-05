package main

import (
	"fmt"

	"dagger/terraform-provider-avassa/internal/dagger"
)

// Build the provider for a specific platform.
func (m *TerraformProviderAvassa) Build(
	// +optional
	os string,
	// +optional
	arch string,
) *dagger.File {
	c := m.base()
	if os != "" {
		c = c.WithEnvVariable("GOOS", os)
	}
	if arch != "" {
		c = c.WithEnvVariable("GOARCH", arch)
	}
	return c.
		WithEnvVariable("CGO_ENABLED", "0").
		WithExec([]string{"go", "build", "-o", "terraform-provider-avassa", "."}).
		File("terraform-provider-avassa")
}

// Builds the provider for all supported platforms.
func (m *TerraformProviderAvassa) BuildAll() *dagger.Directory {
	platforms := []struct {
		OS   string
		Arch string
	}{
		{"linux", "amd64"},
		{"linux", "arm64"},
		{"darwin", "amd64"},
		{"darwin", "arm64"},
		{"windows", "amd64"},
		{"freebsd", "amd64"},
	}

	outputs := dag.Directory()

	for _, p := range platforms {
		binary := m.Build(p.OS, p.Arch)
		path := fmt.Sprintf("build/%s_%s/terraform-provider-avassa", p.OS, p.Arch)
		if p.OS == "windows" {
			path += ".exe"
		}
		outputs = outputs.WithFile(path, binary)
	}

	return outputs
}
