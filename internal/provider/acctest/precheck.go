package acctest

import (
	"os"
	"testing"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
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

	if !avassaapi.HasCredentialsInEnv() {
		t.Skip("Either AVASSA_PROFILE or both AVASSA_API_URL and AVASSA_AUTH_TOKEN must be set for acceptance tests")
	}
}
