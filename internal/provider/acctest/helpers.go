package acctest

import (
	"fmt"
	"net/http"

	"github.com/avassa-systems/terraform-provider-avassa/avassaapi"
	"github.com/avassa-systems/terraform-provider-avassa/internal/clients"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func UniqueName(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, tfacctest.RandStringFromCharSet(8, tfacctest.CharSetAlphaNum))
}

func EnsureDeleted(resourceType, id string, resp any) error {
	if resp == nil {
		return fmt.Errorf("unexpected nil response when checking %s %q deletion", resourceType, id)
	}

	switch v := resp.(type) {
	case *clients.APIResponse:
		if v.NotFound || v.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("%s %s still exists", resourceType, id)
	case *avassaapi.SystemSiteResult:
		if v.NotFound || v.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("%s %s still exists", resourceType, id)
	case *avassaapi.SystemSiteProfileResult:
		if v.NotFound || v.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("%s %s still exists", resourceType, id)
	case *avassaapi.TenantResult:
		if v.NotFound || v.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("%s %s still exists", resourceType, id)
	case *avassaapi.SystemSettingsResult:
		if v.NotFound || v.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("%s %s still exists", resourceType, id)
	case *avassaapi.UserPassResult:
		if v.NotFound || v.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("%s %s still exists", resourceType, id)
	case *avassaapi.AssignedSiteResult:
		if v.NotFound || v.StatusCode == http.StatusNotFound {
			return nil
		}
		return fmt.Errorf("%s %s still exists", resourceType, id)
	default:
		return fmt.Errorf("unsupported response type %T when checking %s %q deletion", resp, resourceType, id)
	}
}
