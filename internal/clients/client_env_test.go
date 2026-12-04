package clients

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	avassasdk "github.com/avassa-systems/avassa-go-sdk"
)

// authCapture starts a server recording the Authorization header of the last request.
func authCapture(t *testing.T) (*httptest.Server, *string) {
	t.Helper()
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	return srv, &got
}

func TestNewClient_UsesEnvWhenMissingBaseURLAndToken(t *testing.T) {
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "https://api.test.com:8443")
	t.Setenv("AVASSA_AUTH_TOKEN", "test-token")

	client, err := NewClient(ClientConfig{Timeout: 1 * time.Second})
	if err != nil {
		t.Fatalf("expected NewClient to succeed, got error: %v", err)
	}

	if client == nil {
		t.Fatalf("expected client to be non-nil")
	}
}

func TestNewClient_DoesNotOverrideExplicitConfig(t *testing.T) {
	srv, gotAuth := authCapture(t)
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", "https://api.env.example")
	t.Setenv("AVASSA_AUTH_TOKEN", "env-token")

	client, err := NewClient(ClientConfig{
		BaseURL: srv.URL,
		Token:   "explicit-token",
		Timeout: 1 * time.Second,
	})
	if err != nil {
		t.Fatalf("expected NewClient to succeed, got error: %v", err)
	}

	// Reaching the explicit server with the explicit token shows that neither
	// BaseURL nor Token was overridden by the environment.
	if _, err := client.Do(context.Background(), http.MethodGet, "/", nil, avassasdk.RequestOptions{}); err != nil {
		t.Fatalf("request to explicit BaseURL failed: %v", err)
	}
	if !strings.Contains(*gotAuth, "explicit-token") {
		t.Fatalf("expected explicit token to be used, got Authorization %q", *gotAuth)
	}
}

func TestNewClient_UsesEnvForOnlyMissingFields(t *testing.T) {
	srv, gotAuth := authCapture(t)
	t.Setenv("AVASSA_PROFILE", "")
	t.Setenv("AVASSA_API_URL", srv.URL)
	t.Setenv("AVASSA_AUTH_TOKEN", "env-token")

	client, err := NewClient(ClientConfig{
		BaseURL: "",
		Token:   "explicit-token",
		Timeout: 1 * time.Second,
	})
	if err != nil {
		t.Fatalf("expected NewClient to succeed, got error: %v", err)
	}

	if _, err := client.Do(context.Background(), http.MethodGet, "/", nil, avassasdk.RequestOptions{}); err != nil {
		t.Fatalf("request to env BaseURL failed: %v", err)
	}
	if !strings.Contains(*gotAuth, "explicit-token") {
		t.Fatalf("expected explicit token to be used, got Authorization %q", *gotAuth)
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
