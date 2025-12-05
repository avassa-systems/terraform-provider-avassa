package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDurationStringValidator_AcceptsValidDuration(t *testing.T) {
	t.Parallel()

	cases := []string{
		"1h30m",
		"1y",
		"2d",
		"1y2d5h",
		"10m30s",
		"5h",
		"30s",
	}

	for _, c := range cases {
		v := durationString()
		req := validator.StringRequest{
			Path:        path.Root("duration"),
			ConfigValue: types.StringValue(c),
		}
		var resp validator.StringResponse

		v.ValidateString(context.Background(), req, &resp)

		if resp.Diagnostics.HasError() {
			t.Errorf("expected no diagnostics for %q, got: %#v", c, resp.Diagnostics)
		}
	}
}

func TestDurationStringValidator_RejectsInvalidDuration(t *testing.T) {
	t.Parallel()

	cases := []string{
		"not-a-duration",
		"1y2d5h30ms", // ms not supported
		"1.5h",       // float not supported
		"",
	}

	for _, c := range cases {
		v := durationString()
		req := validator.StringRequest{
			Path:        path.Root("duration"),
			ConfigValue: types.StringValue(c),
		}
		var resp validator.StringResponse

		v.ValidateString(context.Background(), req, &resp)

		if !resp.Diagnostics.HasError() {
			t.Errorf("expected diagnostics for invalid duration %q", c)
		}
	}
}
