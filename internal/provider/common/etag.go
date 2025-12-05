package common

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

type PrivateStateReader interface {
	GetKey(context.Context, string) ([]byte, diag.Diagnostics)
}

type PrivateStateWriter interface {
	SetKey(context.Context, string, []byte) diag.Diagnostics
}

func ReadETagFromPrivate(ctx context.Context, private PrivateStateReader, diags *diag.Diagnostics) string {
	if private == nil {
		return ""
	}

	raw, d := private.GetKey(ctx, "etag")
	if diags != nil {
		diags.Append(d...)
	}
	if len(raw) == 0 {
		return ""
	}

	var etag string
	if err := json.Unmarshal(raw, &etag); err != nil {
		if diags != nil {
			diags.AddError("Private state error", fmt.Sprintf("Failed to decode ETag from private state: %s", err))
		}
		return ""
	}

	return strings.TrimSpace(etag)
}

func WriteETagToPrivate(ctx context.Context, private PrivateStateWriter, etag string, diags *diag.Diagnostics) {
	if private == nil {
		return
	}

	value := strings.TrimSpace(etag)
	if value == "" {
		d := private.SetKey(ctx, "etag", nil)
		if diags != nil {
			diags.Append(d...)
		}
		return
	}

	encoded, err := json.Marshal(value)
	if err != nil {
		if diags != nil {
			diags.AddError("Private state error", fmt.Sprintf("Failed to encode ETag for private state: %s", err))
		}
		return
	}

	d := private.SetKey(ctx, "etag", encoded)
	if diags != nil {
		diags.Append(d...)
	}
}
