package clients

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestNewClient_UsesExplicitProfileConfig(t *testing.T) {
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

	// Set env vars that would otherwise be used, to ensure explicit profile wins.
	t.Setenv("AVASSA_PROFILE", "")
	// If the client accidentally prefers env vars, it should fail to parse this.
	t.Setenv("AVASSA_API_URL", "not-a-url")
	t.Setenv("AVASSA_AUTH_TOKEN", "env-token")

	client, err := NewClient(ClientConfig{
		Profile:     "my-profile",
		ProfilePath: tmpDir,
		Timeout:     1 * time.Second,
	})
	if err != nil {
		t.Fatalf("expected NewClient to succeed, got error: %v", err)
	}
	if client == nil || client.API == nil {
		t.Fatalf("expected client and client.API to be non-nil")
	}
}
