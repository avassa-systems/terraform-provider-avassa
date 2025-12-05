package provider_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	avassaacctest "github.com/avassa-systems/terraform-provider-avassa/internal/provider/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testAccTenantResourceName = "avassa_tenant.test"
)

func TestAccAvassaTenant_basic(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")
	descriptiveName := "Tenant Basic"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaTenantDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaTenantConfig(name, descriptiveName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccTenantResourceName, "name", name),
					resource.TestCheckResourceAttr(testAccTenantResourceName, "kind", "application-owner"),
					resource.TestCheckResourceAttr(testAccTenantResourceName, "descriptive_name", descriptiveName),
					resource.TestCheckResourceAttr(testAccTenantResourceName, "policies.#", "1"),
					resource.TestCheckResourceAttr(testAccTenantResourceName, "policies.0", "user"),
				),
			},
		},
	})
}

func TestAccAvassaTenant_update(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")
	initialDescriptive := "Tenant Initial"
	updatedDescriptive := "Tenant Updated"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaTenantDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaTenantConfig(name, initialDescriptive),
			},
			{
				Config: testAccAvassaTenantConfig(name, updatedDescriptive),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccTenantResourceName, "descriptive_name", updatedDescriptive),
					resource.TestCheckResourceAttr(testAccTenantResourceName, "kind", "application-owner"),
					resource.TestCheckResourceAttr(testAccTenantResourceName, "policies.#", "1"),
					resource.TestCheckResourceAttr(testAccTenantResourceName, "policies.0", "user"),
				),
			},
		},
	})
}

func TestAccAvassaTenant_import(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")
	descriptiveName := "Tenant Import"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaTenantDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaTenantConfig(name, descriptiveName),
			},
			{
				ResourceName:                         testAccTenantResourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        name,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func testAccCheckAvassaTenantDestroy(t *testing.T) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		client := avassaacctest.AvassaClient(t)

		for _, rs := range state.RootModule().Resources {
			if rs.Type != "avassa_tenant" {
				continue
			}

			resp, err := clients.GetTenant(context.Background(), client, rs.Primary.ID)
			if err != nil {
				return err
			}

			if err := avassaacctest.EnsureDeleted("tenant", rs.Primary.ID, resp); err != nil {
				return err
			}
		}

		return nil
	}
}

func testAccAvassaTenantConfig(name, descriptiveName string) string {
	providerConfig := avassaacctest.ProviderConfig()

	return fmt.Sprintf(`
%s

resource "avassa_tenant" "test" {
  name             = %q
  kind             = "application-owner"
  descriptive_name = %q
	policies         = ["user"]
}
`, providerConfig, name, descriptiveName)
}
