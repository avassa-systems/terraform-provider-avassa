package provider_test

import (
	"fmt"
	"testing"

	avassaacctest "github.com/avassa-systems/terraform-provider-avassa/internal/provider/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAvassaSystemSettingsDataSource(t *testing.T) {
	dataSourceName := "data.avassa_system_settings.test"
	resourceName := "avassa_system_settings.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaSystemSettingsConfig("1h"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "sites_disconnected_grace_period", "1h"),
				),
			},
			{
				Config: testAccAvassaSystemSettingsConfig("1h") + `
data "avassa_system_settings" "test" {
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "sites_disconnected_grace_period", "1h"),
				),
			},
		},
	})
}

func testAccAvassaSystemSettingsConfig(gracePeriod string) string {
	providerConfig := avassaacctest.ProviderConfig()
	return fmt.Sprintf(`
%s

resource "avassa_system_settings" "test" {
  sites_disconnected_grace_period = %q
}
`, providerConfig, gracePeriod)
}
