package main

import (
	"fmt"

	"dagger/terraform-provider-avassa/internal/dagger"
)

type Platform struct {
	OS   string
	Arch string
}

var supportedPlatforms = []Platform{
	{"linux", "amd64"},
	{"linux", "arm64"},
	{"darwin", "amd64"},
	{"darwin", "arm64"},
	{"windows", "amd64"},
	{"windows", "arm64"},
	{"freebsd", "amd64"},
	{"freebsd", "arm64"},
}

func buildArtifactPath(p Platform) string {
	path := fmt.Sprintf("build/%s_%s/terraform-provider-avassa", p.OS, p.Arch)
	if p.OS == "windows" {
		path += ".exe"
	}
	return path
}

// Build the provider for a specific platform.
func (m *TerraformProviderAvassa) Build(
	// +optional
	os string,
	// +optional
	arch string,
	// +optional
	version string,
) *dagger.File {
	c := m.base()
	if os != "" {
		c = c.WithEnvVariable("GOOS", os)
	}
	if arch != "" {
		c = c.WithEnvVariable("GOARCH", arch)
	}

	ldflags := "-s -w"
	if version != "" {
		ldflags += fmt.Sprintf(" -X main.version=%s", version)
	}

	return c.
		WithEnvVariable("CGO_ENABLED", "0").
		WithExec([]string{"go", "build", "-ldflags", ldflags, "-o", "terraform-provider-avassa", "."}).
		File("terraform-provider-avassa")
}

// Builds the provider for all supported platforms.
func (m *TerraformProviderAvassa) BuildAll(
	// +optional
	version string,
) *dagger.Directory {
	outputs := dag.Directory()

	for _, p := range supportedPlatforms {
		binary := m.Build(p.OS, p.Arch, version)
		outputs = outputs.WithFile(buildArtifactPath(p), binary)
	}

	return outputs
}
