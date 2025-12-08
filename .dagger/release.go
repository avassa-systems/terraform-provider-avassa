package main

import (
	"fmt"
	"strings"

	"dagger/terraform-provider-avassa/internal/dagger"
)

// Create a release with all artifacts.
func (m *TerraformProviderAvassa) Release(
	version string,
) *dagger.Directory {
	builds := m.BuildAll(version)

	packager := m.base().
		WithExec([]string{"apt-get", "update"}).
		WithExec([]string{"apt-get", "install", "-y", "zip"})

	outputDir := dag.Directory()

	cleanVersion := strings.TrimPrefix(version, "v")

	manifestName := fmt.Sprintf("terraform-provider-avassa_%s_manifest.json", cleanVersion)
	outputDir = outputDir.WithFile(manifestName, m.Source.File("terraform-registry-manifest.json"))

	for _, p := range supportedPlatforms {
		binary := builds.File(buildArtifactPath(p))

		binaryName := fmt.Sprintf("terraform-provider-avassa_v%s", cleanVersion)
		if p.OS == "windows" {
			binaryName += ".exe"
		}

		zipName := fmt.Sprintf("terraform-provider-avassa_%s_%s_%s.zip", cleanVersion, p.OS, p.Arch)

		zipped := packager.
			WithDirectory("/work", dag.Directory().WithFile(binaryName, binary)).
			WithWorkdir("/work").
			WithExec([]string{"zip", zipName, binaryName}).
			File(zipName)

		outputDir = outputDir.WithFile(zipName, zipped)
	}

	checksumsName := fmt.Sprintf("terraform-provider-avassa_%s_SHA256SUMS", cleanVersion)

	checksums := packager.
		WithDirectory("/work", outputDir).
		WithWorkdir("/work").
		WithExec([]string{"sh", "-c", fmt.Sprintf("sha256sum * > %s", checksumsName)}).
		File(checksumsName)

	return outputDir.WithFile(checksumsName, checksums)
}
