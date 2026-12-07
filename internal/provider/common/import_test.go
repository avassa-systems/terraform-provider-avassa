package common

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

var importTestSchema = schema.Schema{
	Attributes: map[string]schema.Attribute{
		"tenant": schema.StringAttribute{Required: true},
		"name":   schema.StringAttribute{Required: true},
		"url":    schema.StringAttribute{Optional: true},
	},
}

// runImport mimics the framework: the import starts from a null state.
func runImport(t *testing.T, id string, attrs ...string) *resource.ImportStateResponse {
	t.Helper()
	ctx := context.Background()
	typ := importTestSchema.Type().TerraformType(ctx)
	resp := &resource.ImportStateResponse{
		State: tfsdk.State{Schema: importTestSchema, Raw: tftypes.NewValue(typ, nil)},
	}
	ImportStateFromID(ctx, resource.ImportStateRequest{ID: id}, resp, attrs...)
	return resp
}

func stateString(t *testing.T, resp *resource.ImportStateResponse, attr string) types.String {
	t.Helper()
	var v types.String
	resp.State.GetAttribute(context.Background(), path.Root(attr), &v)
	return v
}

func TestImportStateFromIDSetsAttributes(t *testing.T) {
	resp := runImport(t, "my-tenant/my-name", "tenant", "name")
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if got := stateString(t, resp, "tenant").ValueString(); got != "my-tenant" {
		t.Errorf("tenant = %q", got)
	}
	if got := stateString(t, resp, "name").ValueString(); got != "my-name" {
		t.Errorf("name = %q", got)
	}
	if !stateString(t, resp, "url").IsNull() {
		t.Error("url should be null")
	}
}

func TestImportStateFromIDSingleAttribute(t *testing.T) {
	resp := runImport(t, "my-name", "name")
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if got := stateString(t, resp, "name").ValueString(); got != "my-name" {
		t.Errorf("name = %q", got)
	}
}

func TestImportStateFromIDLastValueMayContainSlash(t *testing.T) {
	resp := runImport(t, "my-tenant/auth0/user", "tenant", "name")
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if got := stateString(t, resp, "name").ValueString(); got != "auth0/user" {
		t.Errorf("name = %q", got)
	}
}

func TestImportStateFromIDRejectsMalformedIDs(t *testing.T) {
	for _, id := range []string{"", "my-tenant", "my-tenant/", "/my-name"} {
		resp := runImport(t, id, "tenant", "name")
		if !resp.Diagnostics.HasError() {
			t.Errorf("ID %q: expected an error", id)
		}
	}
}

func TestImportStateFromIDTopLevelSingleton(t *testing.T) {
	resp := runImport(t, "anything")
	if resp.Diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", resp.Diagnostics)
	}
	if resp.State.Raw.IsNull() {
		t.Fatal("state must be a known object, the framework rejects a null import state")
	}
	for _, attr := range []string{"tenant", "name", "url"} {
		if !stateString(t, resp, attr).IsNull() {
			t.Errorf("%s should be null", attr)
		}
	}
}
