package provider_test

import (
	"testing"

	avassaacctest "github.com/avassa-systems/terraform-provider-avassa/internal/provider/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccAvassaTenantDataSource(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")
	descriptiveName := "Tenant Data Source"
	dataSourceName := "data.avassa_tenant.test"
	resourceName := "avassa_tenant.test"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaTenantDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaTenantConfig(name, descriptiveName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(resourceName, "name", name),
				),
			},
			{
				Config: testAccAvassaTenantConfig(name, descriptiveName) + `
data "avassa_tenant" "test" {
  name = avassa_tenant.test.name
}
`,
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(dataSourceName, "name", name),
					resource.TestCheckResourceAttr(dataSourceName, "descriptive_name", descriptiveName),
					resource.TestCheckResourceAttr(dataSourceName, "kind", "application-owner"),
					resource.TestCheckResourceAttr(dataSourceName, "policies.#", "1"),
					resource.TestCheckResourceAttr(dataSourceName, "policies.0", "user"),
				),
			},
		},
	})
}
