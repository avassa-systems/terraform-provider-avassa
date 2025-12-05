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
	testAccSystemSiteProfileResourceName = "avassa_system_site_profile.test"
)

func TestAccAvassaSystemSiteProfile_basic(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaSystemSiteProfileDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaSystemSiteProfileConfig(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "name", name),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.#", "1"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.0.days_of_week.#", "2"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.0.days_of_week.0", "Saturday"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.0.days_of_week.1", "Sunday"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.0.start_time", "02:00"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.0.timezone", "UTC"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.0.duration", "4h"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "application_upgrade_window.#", "1"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "application_upgrade_window.0.days_of_week.#", "1"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "application_upgrade_window.0.days_of_week.0", "Monday"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "application_upgrade_window.0.start_time", "03:00"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "application_upgrade_window.0.timezone", "site-local"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "application_upgrade_window.0.duration", "1h"),
				),
			},
		},
	})
}

func TestAccAvassaSystemSiteProfile_update(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaSystemSiteProfileDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaSystemSiteProfileConfig(name),
			},
			{
				Config: testAccAvassaSystemSiteProfileConfigUpdated(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "name", name),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.#", "1"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "maintenance_window.0.start_time", "04:00"),
					resource.TestCheckResourceAttr(testAccSystemSiteProfileResourceName, "application_upgrade_window.#", "0"),
				),
			},
		},
	})
}

func TestAccAvassaSystemSiteProfile_import(t *testing.T) {
	name := avassaacctest.UniqueName("tf-acc")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaSystemSiteProfileDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaSystemSiteProfileConfig(name),
			},
			{
				ResourceName:                         testAccSystemSiteProfileResourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        name,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func testAccCheckAvassaSystemSiteProfileDestroy(t *testing.T) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		client := avassaacctest.AvassaClient(t)

		for _, rs := range state.RootModule().Resources {
			if rs.Type != "avassa_system_site_profile" {
				continue
			}

			resp, err := clients.GetSiteProfile(context.Background(), client, rs.Primary.ID)
			if err != nil {
				return err
			}

			if !resp.NotFound {
				return fmt.Errorf("site profile %s still exists", rs.Primary.ID)
			}
		}

		return nil
	}
}

func testAccAvassaSystemSiteProfileConfig(name string) string {
	return fmt.Sprintf(`
resource "avassa_system_site_profile" "test" {
  name = "%s"

  maintenance_window = [{
    days_of_week = ["Saturday", "Sunday"]
    start_time   = "02:00"
    timezone     = "UTC"
    duration     = "4h"
  }]

  application_upgrade_window = [{
    days_of_week = ["Monday"]
    start_time   = "03:00"
    timezone     = "site-local"
    duration     = "1h"
  }]
}
`, name)
}

func testAccAvassaSystemSiteProfileConfigUpdated(name string) string {
	return fmt.Sprintf(`
resource "avassa_system_site_profile" "test" {
  name = "%s"

  maintenance_window = [{
    days_of_week = ["Saturday", "Sunday"]
    start_time   = "04:00"
    timezone     = "UTC"
    duration     = "4h"
  }]
}
`, name)
}
