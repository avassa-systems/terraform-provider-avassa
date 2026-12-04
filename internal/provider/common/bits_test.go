package common

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestBitsToSet(t *testing.T) {
	ctx := context.Background()
	want, _ := types.SetValue(types.StringType, []attr.Value{types.StringValue("Saturday"), types.StringValue("Sunday")})
	for _, in := range []string{"Saturday, Sunday", "Saturday Sunday", "Sunday,Saturday"} {
		var diags diag.Diagnostics
		got := BitsToSet(ctx, in, &diags)
		if diags.HasError() {
			t.Fatalf("%q: %v", in, diags)
		}
		if !got.Equal(want) {
			t.Errorf("%q: got %v", in, got)
		}
	}

	var diags diag.Diagnostics
	if got := BitsToSet(ctx, "", &diags); !got.IsNull() {
		t.Errorf("empty: got %v", got)
	}
}

func TestBitsFromSet(t *testing.T) {
	ctx := context.Background()
	set, _ := types.SetValue(types.StringType, []attr.Value{types.StringValue("Sunday"), types.StringValue("Monday")})
	var diags diag.Diagnostics
	if got := BitsFromSet(ctx, set, &diags); got != "Monday Sunday" || diags.HasError() {
		t.Errorf("got %q, %v", got, diags)
	}
	for _, s := range []types.Set{types.SetNull(types.StringType), types.SetUnknown(types.StringType)} {
		diags = nil
		if got := BitsFromSet(ctx, s, &diags); got != "" || diags.HasError() {
			t.Errorf("%v: got %q, %v", s, got, diags)
		}
	}
}
