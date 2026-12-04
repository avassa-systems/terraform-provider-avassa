package acctest

import (
	"fmt"
	"net/http"

	avassasdk "github.com/avassa-systems/avassa-go-sdk"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
)

func UniqueName(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, tfacctest.RandStringFromCharSet(8, tfacctest.CharSetAlphaNum))
}

// EnsureDeleted returns nil when resp shows the object no longer exists.
func EnsureDeleted(resourceType, id string, resp *avassasdk.Result) error {
	if resp == nil {
		return fmt.Errorf("unexpected nil response when checking %s %q deletion", resourceType, id)
	}
	if resp.NotFound || resp.StatusCode == http.StatusNotFound {
		return nil
	}
	return fmt.Errorf("%s %s still exists", resourceType, id)
}
