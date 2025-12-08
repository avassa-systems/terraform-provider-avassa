package provider_test

import (
	"context"
	"fmt"
	"regexp"
	"testing"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	avassaacctest "github.com/avassa-systems/terraform-provider-avassa/internal/provider/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

const (
	testAccUserPassResourceName = "avassa_userpass.test"
)

func TestAccAvassaUserPass_basic(t *testing.T) {
	name := fmt.Sprintf("%s@example.com", avassaacctest.UniqueName("tf-acc"))
	fullname := "Test User"
	password := "SecretPassword123!"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaUserPassDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaUserPassConfig(name, fullname, password, 1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccUserPassResourceName, "name", name),
					resource.TestCheckResourceAttr(testAccUserPassResourceName, "fullname", fullname),
					// password_wo is write-only, so it won't be in state
					resource.TestCheckResourceAttr(testAccUserPassResourceName, "password_min_length", "12"),
				),
			},
		},
	})
}

func TestAccAvassaUserPass_update(t *testing.T) {
	name := fmt.Sprintf("%s@example.com", avassaacctest.UniqueName("tf-acc"))
	initialFullname := "Test User Initial"
	updatedFullname := "Test User Updated"
	password := "SecretPassword123!"
	updatedPassword := "SecretPassword1234!"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaUserPassDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaUserPassConfig(name, initialFullname, password, 1),
			},
			{
				Config: testAccAvassaUserPassConfig(name, updatedFullname, updatedPassword, 2),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccUserPassResourceName, "fullname", updatedFullname),
				),
			},
		},
	})
}

func TestAccAvassaUserPass_import(t *testing.T) {
	name := fmt.Sprintf("%s@example.com", avassaacctest.UniqueName("tf-acc"))
	fullname := "Test User Import"
	password := "SecretPassword123!"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaUserPassDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaUserPassConfig(name, fullname, password, 1),
			},
			{
				ResourceName:                         testAccUserPassResourceName,
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        name,
				ImportStateVerifyIdentifierAttribute: "name",
				// Password is sensitive and not returned by API, so we skip verification
				ImportStateVerifyIgnore: []string{"password_wo", "password_wo_version"},
			},
		},
	})
}

func testAccCheckAvassaUserPassDestroy(t *testing.T) resource.TestCheckFunc {
	return func(state *terraform.State) error {
		client := avassaacctest.AvassaClient(t)

		for _, rs := range state.RootModule().Resources {
			if rs.Type != "avassa_userpass" {
				continue
			}

			resp, err := clients.GetUserPass(context.Background(), client, rs.Primary.ID)
			if err != nil {
				return err
			}

			if err := avassaacctest.EnsureDeleted("userpass", rs.Primary.ID, resp); err != nil {
				return err
			}
		}

		return nil
	}
}

func testAccAvassaUserPassConfig(name, fullname, password string, version int) string {
	providerConfig := avassaacctest.ProviderConfig()

	return fmt.Sprintf(`
%s

resource "avassa_userpass" "test" {
  name                = %q
  fullname            = %q
  password_wo         = %q
  password_wo_version = %d
  password_min_length = 12
	distribute = {
		to = "inherit"
	}
}
`, providerConfig, name, fullname, password, version)
}

func TestAccAvassaUserPass_distribute(t *testing.T) {
	name := fmt.Sprintf("%s@example.com", avassaacctest.UniqueName("tf-acc"))
	fullname := "Test User Distribute"
	password := "SecretPassword123!"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaUserPassDestroy(t),
		Steps: []resource.TestStep{
			{
				Config: testAccAvassaUserPassConfigDistribute(name, fullname, password, "all"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr(testAccUserPassResourceName, "distribute.to", "all"),
				),
			},
		},
	})
}

func testAccAvassaUserPassConfigDistribute(name, fullname, password, distributeTo string) string {
	providerConfig := avassaacctest.ProviderConfig()

	return fmt.Sprintf(`
%s

resource "avassa_userpass" "test" {
  name                = %q
  fullname            = %q
  password_wo         = %q
  password_wo_version = 1
  password_min_length = 12
  distribute = {
    to = %q
  }
}
`, providerConfig, name, fullname, password, distributeTo)
}

func TestAccAvassaUserPass_distribute_conflict(t *testing.T) {
	name := fmt.Sprintf("%s@example.com", avassaacctest.UniqueName("tf-acc"))
	fullname := "Test User Distribute Conflict"
	password := "SecretPassword123!"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { avassaacctest.PreCheck(t) },
		ProtoV6ProviderFactories: avassaacctest.ProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckAvassaUserPassDestroy(t),
		Steps: []resource.TestStep{
			{
				Config:      testAccAvassaUserPassConfigDistributeConflict(name, fullname, password),
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
		},
	})
}

func testAccAvassaUserPassConfigDistributeConflict(name, fullname, password string) string {
	providerConfig := avassaacctest.ProviderConfig()

	return fmt.Sprintf(`
%s

resource "avassa_userpass" "test" {
  name                = %q
  fullname            = %q
  password_wo         = %q
  password_wo_version = 1
  password_min_length = 12
  distribute = {
    to    = "all"
    sites = ["site1"]
  }
}
`, providerConfig, name, fullname, password)
}
