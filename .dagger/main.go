package main

import (
	"dagger/terraform-provider-avassa/internal/dagger"
)

type TerraformProviderAvassa struct {
	// Source directory
	Source *dagger.Directory
}

func New(
	// Source directory
	// +optional
	// +defaultPath="."
	source *dagger.Directory,
) *TerraformProviderAvassa {
	return &TerraformProviderAvassa{
		Source: source,
	}
}

func (m *TerraformProviderAvassa) base() *dagger.Container {
	return dag.Container().
		From("golang:1.25").
		WithMountedCache("/go/pkg/mod", dag.CacheVolume("go-mod")).
		WithMountedCache("/root/.cache/go-build", dag.CacheVolume("go-build")).
		WithWorkdir("/src").
		WithMountedDirectory("/src", m.Source)
}
