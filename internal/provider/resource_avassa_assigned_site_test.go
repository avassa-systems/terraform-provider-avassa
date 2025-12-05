package provider_test

import (
	"context"
	"fmt"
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
	testAccAssignedSiteResourceName = "avassa_assigned_site.test"
)

func TestAccAvassaAssignedSite_basic(t *testing.T) {
	siteName := avassaacctest.UniqueName("tf-acc-site")
	tenantName := avassaacctest.UniqueName("tf-acc-tenant")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaAssignedSiteDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaAssignedSiteConfigBasic(siteName, tenantName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						testAccAssignedSiteResourceName,
						tfjsonpath.New("site"),
						knownvalue.StringExact(siteName),
					),
					statecheck.ExpectKnownValue(
						testAccAssignedSiteResourceName,
						tfjsonpath.New("tenant"),
						knownvalue.StringExact(tenantName),
					),
					statecheck.ExpectKnownValue(
						testAccAssignedSiteResourceName,
						tfjsonpath.New("labels").AtMapKey("env"),
						knownvalue.StringExact("test"),
					),
				},
			},
		},
	})
}

func TestAccAvassaAssignedSite_update(t *testing.T) {
	siteName := avassaacctest.UniqueName("tf-acc-site")
	tenantName := avassaacctest.UniqueName("tf-acc-tenant")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaAssignedSiteDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaAssignedSiteConfigBasic(siteName, tenantName),
			},
			{
				Config: testAccAvassaAssignedSiteConfigUpdated(siteName, tenantName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						testAccAssignedSiteResourceName,
						tfjsonpath.New("labels").AtMapKey("env"),
						knownvalue.StringExact("prod"),
					),
				},
			},
		},
	})
}

func TestAccAvassaAssignedSite_import(t *testing.T) {
	siteName := avassaacctest.UniqueName("tf-acc-site")
	tenantName := avassaacctest.UniqueName("tf-acc-tenant")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaAssignedSiteDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaAssignedSiteConfigBasic(siteName, tenantName),
			},
			{
				ResourceName:                         testAccAssignedSiteResourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        fmt.Sprintf("%s/%s", tenantName, siteName),
				ImportStateVerifyIdentifierAttribute: "site",
			},
		},
	})
}

func testAccCheckAvassaAssignedSiteDestroy(t *testing.T) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		client := avassaacctest.AvassaClient(t)

		for _, rs := range state.RootModule().Resources {
			if rs.Type != "avassa_assigned_site" {
				continue
			}

			site := rs.Primary.Attributes["site"]
			tenant := rs.Primary.Attributes["tenant"]

			resp, err := clients.GetAssignedSite(context.Background(), client, tenant, site)
			if err != nil {
				return err
			}

			if err := avassaacctest.EnsureDeleted("assigned site", site, resp); err != nil {
				return err
			}
		}

		return nil
	}
}

func testAccAvassaAssignedSiteConfigBasic(siteName, tenantName string) string {
	providerConfig := avassaacctest.ProviderConfig()
	return fmt.Sprintf(`
%s

resource "avassa_system_site" "test" {
  name             = %q
  parent_site      = "control-tower"
  descriptive_name = "Test Site"
}

resource "avassa_tenant" "test" {
  name             = %q
  kind             = "application-owner"
  descriptive_name = "Test Tenant"
  policies         = ["user"]
}

resource "avassa_assigned_site" "test" {
  site   = avassa_system_site.test.name
  tenant = avassa_tenant.test.name
  labels = {
    env = "test"
  }
}
`, providerConfig, siteName, tenantName)
}

func testAccAvassaAssignedSiteConfigUpdated(siteName, tenantName string) string {
	providerConfig := avassaacctest.ProviderConfig()
	return fmt.Sprintf(`
%s

resource "avassa_system_site" "test" {
  name             = %q
  parent_site      = "control-tower"
  descriptive_name = "Test Site"
}

resource "avassa_tenant" "test" {
  name             = %q
  kind             = "application-owner"
  descriptive_name = "Test Tenant"
  policies         = ["user"]
}

resource "avassa_assigned_site" "test" {
  site   = avassa_system_site.test.name
  tenant = avassa_tenant.test.name
  labels = {
    env = "prod"
  }
}
`, providerConfig, siteName, tenantName)
}
