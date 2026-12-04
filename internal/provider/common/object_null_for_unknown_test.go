package common

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// nullState returns a tfsdk.State whose Raw is a typed null — simulates no prior state (new resource).
func nullState() tfsdk.State {
	return tfsdk.State{
		Raw: tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, nil),
	}
}

// nonNullState returns a tfsdk.State whose Raw is a non-null value — simulates an existing resource.
func nonNullState() tfsdk.State {
	return tfsdk.State{
		Raw: tftypes.NewValue(tftypes.Object{AttributeTypes: map[string]tftypes.Type{}}, map[string]tftypes.Value{}),
	}
}

func TestObjectNullForUnknownDescriptions(t *testing.T) {
	ctx := context.Background()
	m := ObjectNullForUnknown()
	if m.Description(ctx) == "" {
		t.Error("expected non-empty Description")
	}
	if m.MarkdownDescription(ctx) == "" {
		t.Error("expected non-empty MarkdownDescription")
	}
}

func TestObjectNullForUnknown_KnownPlanValue_Unchanged(t *testing.T) {
	ctx := context.Background()
	attrTypes := map[string]attr.Type{}
	planVal := types.ObjectNull(attrTypes)

	req := planmodifier.ObjectRequest{
		PlanValue: planVal,
		State:     nullState(),
	}
	resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}

	ObjectNullForUnknown().PlanModifyObject(ctx, req, resp)

	if !resp.PlanValue.IsNull() {
		t.Fatalf("expected null plan value to remain null, got %v", resp.PlanValue)
	}
}

func TestObjectNullForUnknown_NullPlanValue_Unchanged(t *testing.T) {
	ctx := context.Background()
	attrTypes := map[string]attr.Type{}
	planVal := types.ObjectNull(attrTypes)

	req := planmodifier.ObjectRequest{
		PlanValue: planVal,
		State:     nonNullState(),
	}
	resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}

	ObjectNullForUnknown().PlanModifyObject(ctx, req, resp)

	if !resp.PlanValue.IsNull() {
		t.Fatalf("expected null plan value to pass through unchanged, got %v", resp.PlanValue)
	}
}

func TestObjectNullForUnknown_UnknownPlanValue_NewResource_BecomesNull(t *testing.T) {
	ctx := context.Background()
	attrTypes := map[string]attr.Type{}
	planVal := types.ObjectUnknown(attrTypes)

	req := planmodifier.ObjectRequest{
		PlanValue: planVal,
		State:     nullState(), // no prior state → new resource
	}
	resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}

	ObjectNullForUnknown().PlanModifyObject(ctx, req, resp)

	if !resp.PlanValue.IsNull() {
		t.Fatalf("expected unknown plan value to become null for new resource, got %v", resp.PlanValue)
	}
}

func TestObjectNullForUnknown_UnknownPlanValue_ExistingResource_UsesStateValue(t *testing.T) {
	ctx := context.Background()
	attrTypes := map[string]attr.Type{}
	planVal := types.ObjectUnknown(attrTypes)
	stateVal := types.ObjectNull(attrTypes) // prior state had a null object

	req := planmodifier.ObjectRequest{
		PlanValue:  planVal,
		State:      nonNullState(), // prior state exists → existing resource
		StateValue: stateVal,
	}
	resp := &planmodifier.ObjectResponse{PlanValue: req.PlanValue}

	ObjectNullForUnknown().PlanModifyObject(ctx, req, resp)

	if resp.PlanValue.IsUnknown() {
		t.Fatalf("expected plan value to be resolved for existing resource, still unknown")
	}
	if !resp.PlanValue.Equal(stateVal) {
		t.Fatalf("expected plan value to equal state value, got %v", resp.PlanValue)
	}
}
