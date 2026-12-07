package common

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// ImportStateFromID populates the import stub state from an import ID that
// consists of the values of attrs separated by "/", for example
// "my-tenant/my-exporter" for attrs "tenant", "name". The last value may
// itself contain "/" (entity alias names do). Read then fetches the
// rest of the object.
// Every value must be non-empty, and every attribute must be a string.
//
// Without attrs (top-level singletons) the ID is not used and the state is
// set to an object with all attributes null.
func ImportStateFromID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, attrs ...string) {
	if len(attrs) == 0 {
		setNullAttributes(ctx, resp)
		return
	}

	// The last attribute keeps any remaining "/", as some names contain one.
	parts := strings.SplitN(req.ID, "/", len(attrs))
	if len(parts) != len(attrs) || slices.Contains(parts, "") {
		resp.Diagnostics.AddError(
			"Unexpected import identifier",
			fmt.Sprintf("Expected an import identifier of the form %q, got %q.", strings.Join(attrs, "/"), req.ID),
		)
		return
	}
	for i, attr := range attrs {
		// Import attributes must be string attributes.
		if d := resp.State.SetAttribute(ctx, path.Root(attr), parts[i]); d.HasError() {
			resp.Diagnostics.AddError("Cannot set import attribute",
				fmt.Sprintf("Failed to set %q from the import identifier; import attributes must be strings.", attr))
			resp.Diagnostics.Append(d...)
			return
		}
	}
}

// setNullAttributes sets the state to a known object whose attributes are all
// null. The framework rejects an import that leaves the state null.
func setNullAttributes(ctx context.Context, resp *resource.ImportStateResponse) {
	obj, ok := resp.State.Schema.Type().TerraformType(ctx).(tftypes.Object)
	if !ok {
		resp.Diagnostics.AddError("Unexpected schema type", "The resource schema is not an object.")
		return
	}
	vals := make(map[string]tftypes.Value, len(obj.AttributeTypes))
	for name, typ := range obj.AttributeTypes {
		vals[name] = tftypes.NewValue(typ, nil)
	}
	resp.State.Raw = tftypes.NewValue(obj, vals)
}
