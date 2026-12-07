package provider

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	dschema "github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	rschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// TestResourceInvariants iterates every registered resource and asserts structural
// properties that the generator must always produce. A failure pinpoints exactly
// which resource and which property is broken — no per-resource test code needed.
func TestResourceInvariants(t *testing.T) {
	ctx := context.Background()
	p := New("test")()

	for _, factory := range p.Resources(ctx) {
		r := factory()

		var metaResp resource.MetadataResponse
		r.Metadata(ctx, resource.MetadataRequest{ProviderTypeName: "avassa"}, &metaResp)

		t.Run(metaResp.TypeName, func(t *testing.T) {
			// Every resource must be configurable with the provider client.
			if _, ok := r.(resource.ResourceWithConfigure); !ok {
				t.Error("must implement ResourceWithConfigure")
			}

			// Every resource must support terraform import.
			if _, ok := r.(resource.ResourceWithImportState); !ok {
				t.Error("must implement ResourceWithImportState")
			}

			var schemaResp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			s := schemaResp.Schema

			// Top-level schema description is required for generated documentation.
			if s.MarkdownDescription == "" {
				t.Error("schema must have a MarkdownDescription")
			}

			// The name attribute is the resource's identity — it must be immutable.
			if nameAttr, ok := s.Attributes["name"]; ok {
				checkResourceNameAttribute(t, ctx, nameAttr)
			}

			// Every attribute must have a description for generated documentation.
			walkResourceAttrs(s.Attributes, "", func(path string, attr rschema.Attribute) {
				if resourceAttrDesc(attr) == "" {
					t.Errorf("attribute %q must have a MarkdownDescription", path)
				}
			})

			if ri, ok := r.(resource.ResourceWithImportState); ok {
				checkImportState(t, ctx, ri, s)
			}
		})
	}
}

// checkImportState verifies that some import ID of the form "a/b/..." is
// accepted, that it yields a non-null state (the framework rejects a null
// import state), and that it only sets required string attributes, i.e. the
// identifying attributes that Read needs.
func checkImportState(t *testing.T, ctx context.Context, r resource.ResourceWithImportState, s rschema.Schema) {
	t.Helper()
	typ := s.Type().TerraformType(ctx)
	for n := 1; n <= 4; n++ {
		parts := make([]string, n)
		for i := range parts {
			parts[i] = fmt.Sprintf("part%d", i)
		}
		resp := resource.ImportStateResponse{
			State: tfsdk.State{Schema: s, Raw: tftypes.NewValue(typ, nil)},
		}
		r.ImportState(ctx, resource.ImportStateRequest{ID: strings.Join(parts, "/")}, &resp)
		if resp.Diagnostics.HasError() {
			continue
		}
		if resp.State.Raw.IsNull() {
			t.Error("ImportState must not leave the state null")
			return
		}
		var vals map[string]tftypes.Value
		if err := resp.State.Raw.As(&vals); err != nil {
			t.Fatalf("import state is not an object: %s", err)
		}
		for name, v := range vals {
			if v.IsNull() {
				continue
			}
			attr, ok := s.Attributes[name].(rschema.StringAttribute)
			if !ok || !attr.Required {
				t.Errorf("ImportState sets %q, which is not a required string attribute", name)
			}
		}
		return
	}
	t.Error("ImportState accepted no import ID with 1 to 4 parts")
}

// TestDataSourceInvariants iterates every registered datasource and asserts the
// same structural properties as resources, adapted for read-only schemas.
func TestDataSourceInvariants(t *testing.T) {
	ctx := context.Background()
	p := New("test")()

	for _, factory := range p.DataSources(ctx) {
		d := factory()

		var metaResp datasource.MetadataResponse
		d.Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "avassa"}, &metaResp)

		t.Run(metaResp.TypeName, func(t *testing.T) {
			// Every datasource must be configurable with the provider client.
			if _, ok := d.(datasource.DataSourceWithConfigure); !ok {
				t.Error("must implement DataSourceWithConfigure")
			}

			var schemaResp datasource.SchemaResponse
			d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
			s := schemaResp.Schema

			// Top-level schema description is required for generated documentation.
			if s.MarkdownDescription == "" {
				t.Error("schema must have a MarkdownDescription")
			}

			// Every attribute must have a description for generated documentation.
			walkDataSourceAttrs(s.Attributes, "", func(path string, attr dschema.Attribute) {
				if dataSourceAttrDesc(attr) == "" {
					t.Errorf("attribute %q must have a MarkdownDescription", path)
				}
			})
		})
	}
}

// checkResourceNameAttribute verifies that the name attribute is Required (not
// Optional) and carries the RequiresReplace plan modifier so that renaming a
// resource forces recreation rather than an in-place update.
func checkResourceNameAttribute(t *testing.T, ctx context.Context, attr rschema.Attribute) {
	t.Helper()
	strAttr, ok := attr.(rschema.StringAttribute)
	if !ok {
		t.Error("name attribute must be a StringAttribute")
		return
	}
	if !strAttr.Required || strAttr.Optional {
		t.Error("name attribute must be Required and not Optional")
	}
	const requiresReplaceDesc = "If the value of this attribute changes, Terraform will destroy and recreate the resource."
	for _, mod := range strAttr.PlanModifiers {
		if mod.Description(ctx) == requiresReplaceDesc {
			return
		}
	}
	t.Error("name attribute must have the RequiresReplace plan modifier")
}

// walkResourceAttrs calls f for every attribute in a resource schema, recursing
// into nested attributes. path uses "/" as a separator (e.g. "network/mtu").
func walkResourceAttrs(attrs map[string]rschema.Attribute, prefix string, f func(string, rschema.Attribute)) {
	for name, attr := range attrs {
		path := prefix + name
		f(path, attr)
		switch a := attr.(type) {
		case rschema.SingleNestedAttribute:
			walkResourceAttrs(a.Attributes, path+"/", f)
		case rschema.ListNestedAttribute:
			walkResourceAttrs(a.NestedObject.Attributes, path+"/", f)
		case rschema.MapNestedAttribute:
			walkResourceAttrs(a.NestedObject.Attributes, path+"/", f)
		case rschema.SetNestedAttribute:
			walkResourceAttrs(a.NestedObject.Attributes, path+"/", f)
		}
	}
}

// walkDataSourceAttrs is the datasource counterpart of walkResourceAttrs.
func walkDataSourceAttrs(attrs map[string]dschema.Attribute, prefix string, f func(string, dschema.Attribute)) {
	for name, attr := range attrs {
		path := prefix + name
		f(path, attr)
		switch a := attr.(type) {
		case dschema.SingleNestedAttribute:
			walkDataSourceAttrs(a.Attributes, path+"/", f)
		case dschema.ListNestedAttribute:
			walkDataSourceAttrs(a.NestedObject.Attributes, path+"/", f)
		case dschema.MapNestedAttribute:
			walkDataSourceAttrs(a.NestedObject.Attributes, path+"/", f)
		case dschema.SetNestedAttribute:
			walkDataSourceAttrs(a.NestedObject.Attributes, path+"/", f)
		}
	}
}

// resourceAttrDesc returns the MarkdownDescription for any resource schema
// attribute type. Returns "" for unknown types (signals a gap in coverage).
func resourceAttrDesc(attr rschema.Attribute) string {
	switch a := attr.(type) {
	case rschema.StringAttribute:
		return a.MarkdownDescription
	case rschema.BoolAttribute:
		return a.MarkdownDescription
	case rschema.Int64Attribute:
		return a.MarkdownDescription
	case rschema.Int32Attribute:
		return a.MarkdownDescription
	case rschema.Float64Attribute:
		return a.MarkdownDescription
	case rschema.ListAttribute:
		return a.MarkdownDescription
	case rschema.MapAttribute:
		return a.MarkdownDescription
	case rschema.SetAttribute:
		return a.MarkdownDescription
	case rschema.SingleNestedAttribute:
		return a.MarkdownDescription
	case rschema.ListNestedAttribute:
		return a.MarkdownDescription
	case rschema.MapNestedAttribute:
		return a.MarkdownDescription
	case rschema.SetNestedAttribute:
		return a.MarkdownDescription
	}
	return ""
}

// dataSourceAttrDesc is the datasource counterpart of resourceAttrDesc.
func dataSourceAttrDesc(attr dschema.Attribute) string {
	switch a := attr.(type) {
	case dschema.StringAttribute:
		return a.MarkdownDescription
	case dschema.BoolAttribute:
		return a.MarkdownDescription
	case dschema.Int64Attribute:
		return a.MarkdownDescription
	case dschema.Int32Attribute:
		return a.MarkdownDescription
	case dschema.Float64Attribute:
		return a.MarkdownDescription
	case dschema.ListAttribute:
		return a.MarkdownDescription
	case dschema.MapAttribute:
		return a.MarkdownDescription
	case dschema.SetAttribute:
		return a.MarkdownDescription
	case dschema.SingleNestedAttribute:
		return a.MarkdownDescription
	case dschema.ListNestedAttribute:
		return a.MarkdownDescription
	case dschema.MapNestedAttribute:
		return a.MarkdownDescription
	case dschema.SetNestedAttribute:
		return a.MarkdownDescription
	}
	return ""
}
