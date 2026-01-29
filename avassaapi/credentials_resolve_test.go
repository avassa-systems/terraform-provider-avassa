package avassaapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveCredentials_ExplicitProfileBeatsEnv(t *testing.T) {
	tmpDir := t.TempDir()
	profileDir := filepath.Join(tmpDir, "my-profile")
	if err := os.MkdirAll(profileDir, 0o755); err != nil {
		t.Fatalf("failed to create profile directory: %v", err)
	}

	cfgContent := `{"host": "api.example.com", "port": 443, "ca_cert": null}`
	if err := os.WriteFile(filepath.Join(profileDir, "cfg"), []byte(cfgContent), 0o644); err != nil {
		t.Fatalf("failed to write cfg file: %v", err)
	}

	userContent := `{"token": "profile-token-123", "expires-in": 3600}`
	if err := os.WriteFile(filepath.Join(profileDir, "user"), []byte(userContent), 0o644); err != nil {
		t.Fatalf("failed to write user file: %v", err)
	}

	// Env vars that would otherwise be used.
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "https://api.env.example")
	t.Setenv("AVASSA_AUTH_TOKEN", "env-token")

	apiURL, token, err := ResolveCredentials("my-profile", tmpDir, "", "")
	if err != nil {
		t.Fatalf("expected resolution to succeed, got error: %v", err)
	}

	if apiURL != "https://api.example.com:443" {
		t.Fatalf("expected apiURL from explicit profile, got %q", apiURL)
	}
	if token != "profile-token-123" {
		t.Fatalf("expected token from explicit profile, got %q", token)
	}
}
