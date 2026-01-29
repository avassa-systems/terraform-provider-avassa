package clients

import (
	"testing"
	"time"
)

func TestNewClient_UsesEnvWhenMissingBaseURLAndToken(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "https://api.test.com:8443")
	t.Setenv("AVASSA_AUTH_TOKEN", "test-token")

	client, err := NewClient(ClientConfig{Timeout: 1 * time.Second})
	if err != nil {
		t.Fatalf("expected NewClient to succeed, got error: %v", err)
	}

	if client == nil || client.API == nil {
		t.Fatalf("expected client and client.API to be non-nil")
	}
}

func TestNewClient_DoesNotOverrideExplicitConfig(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "https://api.env.example")
	t.Setenv("AVASSA_AUTH_TOKEN", "env-token")

	client, err := NewClient(ClientConfig{
		BaseURL: "https://api.explicit.example",
		Token:   "explicit-token",
		Timeout: 1 * time.Second,
	})
	if err != nil {
		t.Fatalf("expected NewClient to succeed, got error: %v", err)
	}

	if client.Config.BaseURL != "https://api.explicit.example" {
		t.Fatalf("expected BaseURL to remain explicit, got %q", client.Config.BaseURL)
	}
	if client.Config.Token != "explicit-token" {
		t.Fatalf("expected Token to remain explicit, got %q", client.Config.Token)
	}
}

func TestNewClient_UsesEnvForOnlyMissingFields(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "https://api.env.example")
	t.Setenv("AVASSA_AUTH_TOKEN", "env-token")

	client, err := NewClient(ClientConfig{
		BaseURL: "",
		Token:   "explicit-token",
		Timeout: 1 * time.Second,
	})
	if err != nil {
		t.Fatalf("expected NewClient to succeed, got error: %v", err)
	}

	if client.Config.Token != "explicit-token" {
		t.Fatalf("expected Token to remain explicit, got %q", client.Config.Token)
	}
}

func TestNewClient_ErrorsWhenMissingConfigAndEnv(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "")
	t.Setenv("AVASSA_AUTH_TOKEN", "")

	if _, err := NewClient(ClientConfig{Timeout: 1 * time.Second}); err == nil {
		t.Fatalf("expected error when config and env are missing")
	}
}
