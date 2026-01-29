package avassaapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveCredentials_WithEnvProfile(t *testing.T) {
	tmpDir := t.TempDir()
	profileDir := filepath.Join(tmpDir, "test-profile")
	if err := os.MkdirAll(profileDir, 0o755); err != nil {
		t.Fatalf("failed to create profile directory: %v", err)
	}

	cfgContent := `{"host": "api.example.com", "port": 443, "ca_cert": null}`
	if err := os.WriteFile(filepath.Join(profileDir, "cfg"), []byte(cfgContent), 0o644); err != nil {
		t.Fatalf("failed to write cfg file: %v", err)
	}

	userContent := `{"token": "test-token-123", "expires-in": 3600}`
	if err := os.WriteFile(filepath.Join(profileDir, "user"), []byte(userContent), 0o644); err != nil {
		t.Fatalf("failed to write user file: %v", err)
	}

	t.Setenv("AVASSA_PROFILE", "test-profile")

	apiURL, authToken, err := ResolveCredentials("", tmpDir, "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedURL := "https://api.example.com:443"
	if apiURL != expectedURL {
		t.Errorf("expected apiURL %q, got %q", expectedURL, apiURL)
	}

	expectedToken := "test-token-123"
	if authToken != expectedToken {
		t.Errorf("expected authToken %q, got %q", expectedToken, authToken)
	}
}

func TestResolveCredentials_WithEnvDirectConfig(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "https://api.test.com:8443")
	t.Setenv("AVASSA_AUTH_TOKEN", "direct-token-456")

	apiURL, authToken, err := ResolveCredentials("", "", "", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expectedURL := "https://api.test.com:8443"
	if apiURL != expectedURL {
		t.Errorf("expected apiURL %q, got %q", expectedURL, apiURL)
	}

	expectedToken := "direct-token-456"
	if authToken != expectedToken {
		t.Errorf("expected authToken %q, got %q", expectedToken, authToken)
	}
}

func TestResolveCredentials_MissingAPIURL(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "")
	t.Setenv("AVASSA_AUTH_TOKEN", "token")

	if _, _, err := ResolveCredentials("", "", "", ""); err == nil {
		t.Fatal("expected error when AVASSA_API_URL is missing, got nil")
	}
}

func TestResolveCredentials_MissingAuthToken(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_AUTH_TOKEN", "")
	t.Setenv("AVASSA_API_URL", "https://api.test.com")

	if _, _, err := ResolveCredentials("", "", "", ""); err == nil {
		t.Fatal("expected error when AVASSA_AUTH_TOKEN is missing, got nil")
	}
}

func TestHasCredentialsInEnv_WithProfile(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "some-profile")

	if !HasCredentialsInEnv() {
		t.Error("expected HasCredentialsInEnv to return true when AVASSA_PROFILE is set")
	}
}

func TestHasCredentialsInEnv_WithDirectConfig(t *testing.T) {
	t.Setenv("AVASSA_API_URL", "https://api.test.com")
	t.Setenv("AVASSA_AUTH_TOKEN", "token")

	if !HasCredentialsInEnv() {
		t.Error("expected HasCredentialsInEnv to return true when direct config is set")
	}
}

func TestHasCredentialsInEnv_MissingAll(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "")
	t.Setenv("AVASSA_AUTH_TOKEN", "")

	if HasCredentialsInEnv() {
		t.Error("expected HasCredentialsInEnv to return false when no credentials are set")
	}
}

func TestHasCredentialsInEnv_IncompleteDirectConfig(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "https://api.test.com")
	t.Setenv("AVASSA_AUTH_TOKEN", "")

	if HasCredentialsInEnv() {
		t.Error("expected HasCredentialsInEnv to return false when only API URL is set")
	}
}
