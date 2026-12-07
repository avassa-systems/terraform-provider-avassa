package provider

// Acceptance tests. They run against a real Avassa environment and only when
// TF_ACC is set, see `make testacc`. Credentials come from the environment:
// AVASSA_PROFILE, or AVASSA_API_URL and AVASSA_AUTH_TOKEN, with the rights of
// a top site provider. The tests create and delete objects, and change and
// reset system-wide settings, so use a disposable environment.

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"avassa": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	if os.Getenv("AVASSA_PROFILE") != "" {
		return
	}
	if os.Getenv("AVASSA_API_URL") == "" || os.Getenv("AVASSA_AUTH_TOKEN") == "" {
		t.Fatal("set AVASSA_PROFILE, or AVASSA_API_URL and AVASSA_AUTH_TOKEN, for acceptance tests")
	}
}

// testAccName returns a unique object name, so that tests can be rerun and
// run in parallel without colliding with leftovers.
func testAccName() string {
	return acctest.RandomWithPrefix("tfacc")
}

// testAccClient returns an API client configured from the environment, for
// checking the API directly (e.g. in CheckDestroy).
func testAccClient(t *testing.T) *clients.Client {
	t.Helper()
	c, err := clients.NewClient(clients.ClientConfig{})
	if err != nil {
		t.Fatalf("creating API client: %s", err)
	}
	return c
}

// testAccCheckDestroyed returns a CheckDestroy function that verifies, for
// every resource of type typ left in the state, that get reports the object
// as gone.
func testAccCheckDestroyed(t *testing.T, typ string, get func(ctx context.Context, c *clients.Client, attrs map[string]string) (bool, error)) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		ctx := context.Background()
		c := testAccClient(t)
		for _, rs := range s.RootModule().Resources {
			if rs.Type != typ {
				continue
			}
			notFound, err := get(ctx, c, rs.Primary.Attributes)
			if err != nil {
				return err
			}
			if !notFound {
				return fmt.Errorf("%s %v still exists", typ, rs.Primary.Attributes)
			}
		}
		return nil
	}
}

func stringValue(addr, attr, want string) statecheck.StateCheck {
	return statecheck.ExpectKnownValue(addr, tfjsonpath.New(attr), knownvalue.StringExact(want))
}

// testAccParentTenant returns the tenant the credentials belong to, from
// AVASSA_ACC_PARENT_TENANT. Tests that create sub-tenants need it, as a
// tenant's policies are policies of its parent tenant.
func testAccParentTenant(t *testing.T) string {
	t.Helper()
	if os.Getenv("TF_ACC") == "" {
		t.Skip("acceptance test: set TF_ACC=1 to run, see `make testacc`")
	}
	parent := os.Getenv("AVASSA_ACC_PARENT_TENANT")
	if parent == "" {
		t.Fatal("set AVASSA_ACC_PARENT_TENANT to the tenant of the acceptance test credentials")
	}
	return parent
}

func TestAccTenant(t *testing.T) {
	parent := testAccParentTenant(t)
	name := testAccName()
	policy := testAccName()
	config := func(desc string) string {
		return fmt.Sprintf(`
resource "avassa_policy" "test" {
  tenant = %q
  name   = %q
}

resource "avassa_tenant" "test" {
  name             = %q
  kind             = "application-owner"
  descriptive_name = %q
  policies         = [avassa_policy.test.name]
}
`, parent, policy, name, desc)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckDestroyed(t, "avassa_tenant", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
				res, err := clients.GetTnt(ctx, c, a["name"])
				return err == nil && res.NotFound, err
			}),
			testAccCheckDestroyed(t, "avassa_policy", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
				res, err := clients.GetPolicy(ctx, c, a["tenant"], a["name"])
				return err == nil && res.NotFound, err
			}),
		),
		Steps: []resource.TestStep{
			{
				Config: config("Acceptance test"),
				ConfigStateChecks: []statecheck.StateCheck{
					stringValue("avassa_tenant.test", "name", name),
					stringValue("avassa_tenant.test", "descriptive_name", "Acceptance test"),
				},
			},
			{
				Config: config("Acceptance test, updated"),
				ConfigStateChecks: []statecheck.StateCheck{
					stringValue("avassa_tenant.test", "descriptive_name", "Acceptance test, updated"),
				},
			},
			{
				ResourceName:                         "avassa_tenant.test",
				ImportState:                          true,
				ImportStateId:                        name,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func TestAccApprole(t *testing.T) {
	name := testAccName()
	config := func(ttl string) string {
		return fmt.Sprintf(`
resource "avassa_approle" "test" {
  name      = %q
  token_ttl = %q
}
`, name, ttl)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: testAccCheckDestroyed(t, "avassa_approle", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
			res, err := clients.GetApprole(ctx, c, a["name"])
			return err == nil && res.NotFound, err
		}),
		Steps: []resource.TestStep{
			{
				Config:            config("1h"),
				ConfigStateChecks: []statecheck.StateCheck{stringValue("avassa_approle.test", "token_ttl", "1h")},
			},
			{
				Config:            config("2h"),
				ConfigStateChecks: []statecheck.StateCheck{stringValue("avassa_approle.test", "token_ttl", "2h")},
			},
			{
				ResourceName:                         "avassa_approle.test",
				ImportState:                          true,
				ImportStateId:                        name,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

func TestAccUserpass(t *testing.T) {
	name := testAccName() + "@example.com"
	config := func(fullname string) string {
		return fmt.Sprintf(`
resource "avassa_userpass" "test" {
  name     = %q
  fullname = %q
  password = "Acc-Test-Passw0rd!"
}
`, name, fullname)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: testAccCheckDestroyed(t, "avassa_userpass", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
			res, err := clients.GetUserpass(ctx, c, a["name"])
			return err == nil && res.NotFound, err
		}),
		Steps: []resource.TestStep{
			{
				Config:            config("Acceptance Test"),
				ConfigStateChecks: []statecheck.StateCheck{stringValue("avassa_userpass.test", "fullname", "Acceptance Test")},
			},
			{
				Config:            config("Acceptance Test Updated"),
				ConfigStateChecks: []statecheck.StateCheck{stringValue("avassa_userpass.test", "fullname", "Acceptance Test Updated")},
			},
			{
				ResourceName:                         "avassa_userpass.test",
				ImportState:                          true,
				ImportStateId:                        name,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
				// The API never returns the password.
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}

func TestAccSiteProfile(t *testing.T) {
	name := testAccName()
	config := func(days string) string {
		return fmt.Sprintf(`
resource "avassa_site_profile" "test" {
  name = %q

  application_upgrade_windows = [{
    days_of_week = %s
    start_time   = "02:00"
    timezone     = "UTC"
    duration     = "4h"
  }]
}
`, name, days)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: testAccCheckDestroyed(t, "avassa_site_profile", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
			res, err := clients.GetSiteProfile(ctx, c, a["name"])
			return err == nil && res.NotFound, err
		}),
		Steps: []resource.TestStep{
			{Config: config(`["Saturday", "Sunday"]`)},
			{Config: config(`["Sunday"]`)},
			{
				ResourceName:                         "avassa_site_profile.test",
				ImportState:                          true,
				ImportStateId:                        name,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

// TestAccVaultSecret covers a nested resource (import ID "vault/name").
func TestAccVaultSecret(t *testing.T) {
	vault := testAccName()
	secret := testAccName()
	config := func(value string) string {
		return fmt.Sprintf(`
resource "avassa_vault" "test" {
  name = %q
}

resource "avassa_vault_secret" "test" {
  vault = avassa_vault.test.name
  name  = %q
  data = {
    key = %q
  }
}
`, vault, secret, value)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckDestroyed(t, "avassa_vault_secret", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
				res, err := clients.GetVaultSecret(ctx, c, a["vault"], a["name"])
				return err == nil && res.NotFound, err
			}),
			testAccCheckDestroyed(t, "avassa_vault", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
				res, err := clients.GetVault(ctx, c, a["name"])
				return err == nil && res.NotFound, err
			}),
		),
		Steps: []resource.TestStep{
			{Config: config("first")},
			{Config: config("second")},
			{
				ResourceName:                         "avassa_vault_secret.test",
				ImportState:                          true,
				ImportStateId:                        vault + "/" + secret,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

// TestAccJwtIssuerRole covers a resource that references another one (the
// signing key) and a nested resource.
func TestAccJwtIssuerRole(t *testing.T) {
	key := testAccName()
	issuer := testAccName()
	role := testAccName()
	config := func(audience string) string {
		return fmt.Sprintf(`
resource "avassa_transit_key" "test" {
  name             = %q
  cipher           = "ecdsa-p256"
  deletion_allowed = true
}

resource "avassa_jwt_issuer" "test" {
  name        = %q
  signing_key = avassa_transit_key.test.name
  default_ttl = "1h"
}

resource "avassa_jwt_issuer_role" "test" {
  jwt_issuer        = avassa_jwt_issuer.test.name
  name              = %q
  allowed_audiences = [%q]
}
`, key, issuer, role, audience)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy: resource.ComposeTestCheckFunc(
			testAccCheckDestroyed(t, "avassa_jwt_issuer", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
				res, err := clients.GetJwtIssuer(ctx, c, a["name"])
				return err == nil && res.NotFound, err
			}),
			testAccCheckDestroyed(t, "avassa_transit_key", func(ctx context.Context, c *clients.Client, a map[string]string) (bool, error) {
				res, err := clients.GetTransitKey(ctx, c, a["name"])
				return err == nil && res.NotFound, err
			}),
		),
		Steps: []resource.TestStep{
			{Config: config("service-a")},
			{Config: config("service-b")},
			{
				ResourceName:                         "avassa_jwt_issuer_role.test",
				ImportState:                          true,
				ImportStateId:                        issuer + "/" + role,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
			},
			{
				ResourceName:                         "avassa_transit_key.test",
				ImportState:                          true,
				ImportStateId:                        key,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}

// TestAccUserpassSettings covers a top-level singleton. Destroying it resets
// the settings to their defaults, so it changes the whole environment.
func TestAccUserpassSettings(t *testing.T) {
	config := func(minLength int) string {
		return fmt.Sprintf(`
resource "avassa_userpass_settings" "test" {
  password_min_length           = %d
  allowed_failed_login_attempts = 5
}
`, minLength)
	}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config(12),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("avassa_userpass_settings.test", tfjsonpath.New("password_min_length"), knownvalue.Int64Exact(12)),
				},
			},
			{
				Config: config(14),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue("avassa_userpass_settings.test", tfjsonpath.New("password_min_length"), knownvalue.Int64Exact(14)),
				},
			},
			{
				ResourceName:      "avassa_userpass_settings.test",
				ImportState:       true,
				ImportStateId:     "userpass_settings", // not used for singletons
				ImportStateVerify: true,
				// Singletons have no identifying attribute; any attribute that
				// is set in the configuration matches the single instance.
				ImportStateVerifyIdentifierAttribute: "allowed_failed_login_attempts",
			},
		},
	})
}
