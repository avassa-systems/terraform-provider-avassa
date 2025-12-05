package provider

import (
	"context"
	"fmt"
	"regexp"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

var _ validator.String = durationStringValidator{}

var durationRegex = regexp.MustCompile(`^(\d+y)?(\d+d)?(\d+h)?(\d+m)?(\d+s)?$`)

func durationString() validator.String {
	return durationStringValidator{}
}

type durationStringValidator struct{}

func (v durationStringValidator) Description(_ context.Context) string {
	return "Duration must be a valid duration string. Format: [<digits>y][<digits>d][<digits>h][<digits>m][<digits>s]"
}

func (v durationStringValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v durationStringValidator) ValidateString(ctx context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() {
		return
	}

	value := req.ConfigValue.ValueString()

	if value == "" {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			v.Description(ctx),
			fmt.Sprintf("%q cannot be parsed as a duration", value),
		)
		return
	}

	if !durationRegex.MatchString(value) {
		resp.Diagnostics.AddAttributeError(
			req.Path,
			v.Description(ctx),
			fmt.Sprintf("%q cannot be parsed as a duration. Expected format: [<digits>y][<digits>d][<digits>h][<digits>m][<digits>s]", value),
		)
	}
}
