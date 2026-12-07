package acctest

import (
	"os"
	"strings"
	"testing"

	providerpkg "github.com/avassa-systems/terraform-provider-avassa/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var ProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"avassa": providerserver.NewProtocol6WithError(providerpkg.New("test")()),
}

func PreCheck(t *testing.T) {
	t.Helper()

	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC must be set for acceptance tests")
	}

	if !hasCredentialsInEnv() {
		t.Skip("Either AVASSA_PROFILE or both AVASSA_API_URL and AVASSA_AUTH_TOKEN must be set for acceptance tests")
	}
}

func hasCredentialsInEnv() bool {
	if strings.TrimSpace(os.Getenv("AVASSA_PROFILE")) != "" {
		return true
	}
	return strings.TrimSpace(os.Getenv("AVASSA_API_URL")) != "" &&
		strings.TrimSpace(os.Getenv("AVASSA_AUTH_TOKEN")) != ""
}
