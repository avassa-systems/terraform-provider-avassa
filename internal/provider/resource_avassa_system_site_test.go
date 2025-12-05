package provider_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	avassaacctest "github.com/avassa-systems/terraform-provider-avassa/internal/provider/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	testAccSystemSiteResourceName = "avassa_system_site.test"
)

func TestAccAvassaSystemSite_basic(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaSystemSiteDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaSystemSiteConfigBasic(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						testAccSystemSiteResourceName,
						tfjsonpath.New("name"),
						knownvalue.StringExact(name),
					),
					statecheck.ExpectKnownValue(
						testAccSystemSiteResourceName,
						tfjsonpath.New("type"),
						knownvalue.StringExact("edge"),
					),
					statecheck.ExpectKnownValue(
						testAccSystemSiteResourceName,
						tfjsonpath.New("parent_site"),
						knownvalue.StringExact("control-tower"),
					),
				},
			},
		},
	})
}

func TestAccAvassaSystemSite_update(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaSystemSiteDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaSystemSiteConfigBasic(name),
			},
			{
				Config: testAccAvassaSystemSiteConfigUpdated(name),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						testAccSystemSiteResourceName,
						tfjsonpath.New("parent_site"),
						knownvalue.StringExact("control-tower"),
					),
				},
			},
		},
	})
}

func TestAccAvassaSystemSite_import(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaSystemSiteDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaSystemSiteConfigBasic(name),
			},
			{
				ResourceName:                         testAccSystemSiteResourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        name,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func TestAccAvassaSystemSite_invalidType(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccAvassaSystemSiteConfigInvalid("tf-invalid"),
				ExpectError: regexp.MustCompile(`Attribute type value must be one of`),
			},
		},
	})
}

func testAccCheckAvassaSystemSiteDestroy(t *testing.T) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		client := avassaacctest.AvassaClient(t)

		for _, rs := range state.RootModule().Resources {
			if rs.Type != "avassa_system_site" {
				continue
			}

			resp, err := clients.GetSite(context.Background(), client, rs.Primary.ID)
			if err != nil {
				return err
			}

			if err := avassaacctest.EnsureDeleted("system site", rs.Primary.ID, resp); err != nil {
				return err
			}
		}

		return nil
	}
}

func testAccAvassaSystemSiteConfigBasic(name string) string {
	providerConfig := avassaacctest.ProviderConfig()
	return fmt.Sprintf(`
%s

resource "avassa_system_site" "test" {
  name             = %q
	parent_site      = "control-tower"
	descriptive_name = "Test Site"
}
`, providerConfig, name)
}

func testAccAvassaSystemSiteConfigUpdated(name string) string {
	providerConfig := avassaacctest.ProviderConfig()
	return fmt.Sprintf(`
%s

resource "avassa_system_site" "test" {
  name              = %q
	parent_site       = "control-tower"
	type              = "edge"
	descriptive_name  = "Updated Test Site"
}
`, providerConfig, name)
}

func testAccAvassaSystemSiteConfigInvalid(name string) string {
	providerConfig := avassaacctest.ProviderConfig()
	return fmt.Sprintf(`
%s

resource "avassa_system_site" "test" {
  name = %q
  type = "unsupported"
}
`, providerConfig, name)
}
