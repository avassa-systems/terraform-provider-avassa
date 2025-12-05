package acctest

import (
	"testing"
	"time"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
)

func AvassaClient(t testing.TB) *clients.Client {
	t.Helper()

	apiURL, token, err := avassaapi.GetCredentialsFromEnv("")
	if err != nil {
		t.Fatalf("failed to read Avassa credentials from environment: %v", err)
	}

	client, err := clients.NewClient(clients.ClientConfig{
		BaseURL: apiURL,
		Token:   token,
		Timeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("failed to initialize Avassa client: %v", err)
	}

	return client
}
