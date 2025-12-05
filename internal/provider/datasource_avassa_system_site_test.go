package provider_test

import (
	"testing"

	avassaacctest "github.com/avassa-systems/terraform-provider-avassa/internal/provider/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAvassaSystemSiteDataSource(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")
	dataSourceName := "data.avassa_system_site.test"
	resourceName := "avassa_system_site.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaSystemSiteDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaSystemSiteConfigBasic(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", name),
				),
			},
			{
				Config: testAccAvassaSystemSiteConfigBasic(name) + `
data "avassa_system_site" "test" {
  name = avassa_system_site.test.name
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "name", name),
					resource.TestCheckResourceAttr(dataSourceName, "type", "edge"),
					resource.TestCheckResourceAttr(dataSourceName, "parent_site", "control-tower"),
					resource.TestCheckResourceAttr(dataSourceName, "descriptive_name", "Test Site"),
				),
			},
		},
	})
}
