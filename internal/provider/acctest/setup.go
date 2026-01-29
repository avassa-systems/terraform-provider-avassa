package acctest

import (
	"testing"
	"time"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
)

func AvassaClient(t testing.TB) *clients.Client {
	t.Helper()

	client, err := clients.NewClient(clients.ClientConfig{
		// Intentionally omit BaseURL and Token so avassaapi handles credential
		// resolution (profile first, then direct environment variables).
		BaseURL: "",
		Token:   "",
		Timeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("failed to initialize Avassa client: %v", err)
	}

	return client
}
