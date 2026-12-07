package common

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// ObjectNullForUnknown returns a plan modifier that converts an unknown
// Optional+Computed SingleNestedAttribute to null when there is no prior state
// (new resource creation), and uses the prior state value on subsequent plans.
// Limitation: the prior value is reused even if sibling attributes change, so
// only use this for attributes the API does not recompute on update.
// This prevents "received unknown value" errors for pointer-typed struct fields.
func ObjectNullForUnknown() planmodifier.Object {
	return objectNullForUnknownModifier{}
}

type objectNullForUnknownModifier struct{}

func (m objectNullForUnknownModifier) Description(_ context.Context) string {
	return "Converts unknown optional+computed nested object to null for new resources, uses prior state otherwise."
}

func (m objectNullForUnknownModifier) MarkdownDescription(_ context.Context) string {
	return "Converts unknown optional+computed nested object to null for new resources, uses prior state otherwise."
}

func (m objectNullForUnknownModifier) PlanModifyObject(ctx context.Context, req planmodifier.ObjectRequest, resp *planmodifier.ObjectResponse) {
	if !req.PlanValue.IsUnknown() {
		return
	}
	if req.State.Raw.IsNull() || req.StateValue.IsNull() {
		// New resource — convert unknown to null so pointer-typed fields (e.g. *FooCfg) work.
		resp.PlanValue = types.ObjectNull(req.PlanValue.AttributeTypes(ctx))
		return
	}
	// Existing resource — use prior state value to suppress spurious diffs.
	resp.PlanValue = req.StateValue
}
