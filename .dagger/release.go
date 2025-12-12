package main

import (
	"context"
	"fmt"
	"strings"

	"dagger/terraform-provider-avassa/internal/dagger"
)

// Release is a chainable release build result.
//
// Test local release:
//
//	dagger call release --version vX.Y.Z artifacts export --path ./dist
//
// CI usage:
//
//	dagger call release --version vX.Y.Z sign --sign-url env:SIGN_URL --sign-token env:SIGN_TOKEN export --path ./dist
type Release struct {
	Version      string
	ArtifactsDir *dagger.Directory
}

// Artifacts returns the release artifacts directory.
func (r *Release) Artifacts() *dagger.Directory {
	return r.ArtifactsDir
}

// Sign signs the SHA256SUMS file using a remote OpenPGP signing service.
//
// This uses SIGN_URL and SIGN_TOKEN provided as parameters (both are secrets).
// The signing service is expected to implement the Strongbox OpenPGP sign API:
// https://avassa-api.redoc.ly/tag/Transit-Keys#operation/v1_state_strongbox_transit_keys_transit_key_name_openpgp_sign_post
//
// It produces a detached signature file next to the checksums file:
//
//	terraform-provider-avassa_<version>_SHA256SUMS.sig
func (r *Release) Sign(
	ctx context.Context,
	// Full URL to the OpenPGP signing endpoint.
	signURL *dagger.Secret,
	// Bearer token to authenticate to the signing endpoint.
	signToken *dagger.Secret,
) (*dagger.Directory, error) {
	cleanVersion := strings.TrimPrefix(r.Version, "v")
	checksumsName := fmt.Sprintf("terraform-provider-avassa_%s_SHA256SUMS", cleanVersion)
	sigName := checksumsName + ".sig"

	signer := dag.Container().
		From("debian:stable-slim").
		WithExec([]string{"apt-get", "update"}).
		WithExec([]string{"apt-get", "install", "-y", "--no-install-recommends", "ca-certificates", "curl", "coreutils", "jq"}).
		WithDirectory("/work", r.ArtifactsDir).
		WithWorkdir("/work").
		WithSecretVariable("SIGN_URL", signURL).
		WithSecretVariable("SIGN_TOKEN", signToken)

	// Build a JSON payload (with base64 text) and pipe it directly into curl.
	// We request JSON back, extract `.signature`, base64-decode it, and fail if missing/empty.
	signer = signer.WithExec([]string{"sh", "-eux", "-c", fmt.Sprintf(`b64="$(base64 -w0 < '%s')"
printf '{"text":"%%s","armor":false,"base64-encoded":true,"hash-algorithm":"sha256"}' "$b64" \
	| curl -fsSL \
			-H "Authorization: Bearer $SIGN_TOKEN" \
			-H "Content-Type: application/json" \
			-H "Accept: application/json" \
			--data @- \
			"$SIGN_URL" \
	| jq -r '.signature // empty' \
	| base64 -d > '%s'

test -s '%s'`, checksumsName, sigName, sigName)})

	sigFile := signer.File(sigName)
	return r.ArtifactsDir.WithFile(sigName, sigFile), nil
}

// Create a release with all artifacts.
func (m *TerraformProviderAvassa) Release(
	version string,
	// +optional
) *Release {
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

	releaseArtifacts := packager.
		WithDirectory("/work", outputDir).
		WithWorkdir("/work").
		WithExec([]string{"sh", "-c", fmt.Sprintf("sha256sum * > %s", checksumsName)})

	checksums := releaseArtifacts.File(checksumsName)
	outputDir = outputDir.WithFile(checksumsName, checksums)

	return &Release{
		Version:      version,
		ArtifactsDir: outputDir,
	}
}
