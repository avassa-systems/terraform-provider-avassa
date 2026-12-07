package common

import (
	"context"
	"sort"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// YANG bits values (for example days-of-week) are a set of names. In
// Terraform they are a set of strings; the API takes them as one string of
// space separated names and returns them separated by ", ".

// BitsFromSet converts a set of names to the API representation. A null or
// unknown set gives the empty string.
func BitsFromSet(ctx context.Context, set types.Set, diags *diag.Diagnostics) string {
	if set.IsNull() || set.IsUnknown() {
		return ""
	}
	var names []string
	diags.Append(set.ElementsAs(ctx, &names, false)...)
	sort.Strings(names)
	return strings.Join(names, " ")
}

// BitsToSet converts the API representation to a set of names. Names may be
// separated by spaces and/or commas. An empty string gives a null set.
func BitsToSet(ctx context.Context, bits string, diags *diag.Diagnostics) types.Set {
	names := strings.FieldsFunc(bits, func(r rune) bool { return r == ',' || r == ' ' })
	if len(names) == 0 {
		return types.SetNull(types.StringType)
	}
	set, d := types.SetValueFrom(ctx, types.StringType, names)
	diags.Append(d...)
	return set
}
