package common

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	avassasdk "github.com/avassa-systems/avassa-go-sdk"
	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestAppendAPIError_NilError(t *testing.T) {
	var diags diag.Diagnostics
	AppendAPIError(&diags, nil)
	if diags.HasError() {
		t.Fatalf("expected no diagnostics for nil error, got %v", diags)
	}
}

func TestAppendAPIError_NilDiagnostics(t *testing.T) {
	// Must not panic when diags is nil.
	AppendAPIError(nil, errors.New("some error"))
}

func TestAppendAPIError_ETagMismatch(t *testing.T) {
	var diags diag.Diagnostics
	AppendAPIError(&diags, &avassasdk.APIError{
		StatusCode: http.StatusPreconditionFailed,
		Message:    "etag conflict",
		Method:     "PUT",
		Endpoint:   "/api/v1/resource",
	})

	if !diags.HasError() {
		t.Fatalf("expected diagnostics for 412 error")
	}
	d := diags[0]
	if d.Severity() != diag.SeverityError {
		t.Fatalf("expected error severity")
	}
	if d.Summary() != "ETag mismatch" {
		t.Fatalf("expected summary %q, got %q", "ETag mismatch", d.Summary())
	}
	if !contains(d.Detail(), "etag conflict") {
		t.Fatalf("expected detail to contain error message, got %q", d.Detail())
	}
}

func TestAppendAPIError_APIError(t *testing.T) {
	var diags diag.Diagnostics
	AppendAPIError(&diags, &avassasdk.APIError{
		StatusCode: http.StatusInternalServerError,
		Message:    "internal error",
		Method:     "POST",
		Endpoint:   "/api/v1/sites",
	})

	if !diags.HasError() {
		t.Fatalf("expected diagnostics for 500 error")
	}
	d := diags[0]
	if d.Summary() != "Avassa API error" {
		t.Fatalf("expected summary %q, got %q", "Avassa API error", d.Summary())
	}
	detail := d.Detail()
	for _, want := range []string{"POST", "/api/v1/sites", "500", "internal error"} {
		if !contains(detail, want) {
			t.Fatalf("expected detail to contain %q, got %q", want, detail)
		}
	}
}

func TestAppendAPIError_WrappedAPIError(t *testing.T) {
	var diags diag.Diagnostics
	wrapped := fmt.Errorf("operation failed: %w", &avassasdk.APIError{
		StatusCode: http.StatusNotFound,
		Message:    "not found",
		Method:     "GET",
		Endpoint:   "/api/v1/tenants/foo",
	})

	AppendAPIError(&diags, wrapped)

	if !diags.HasError() {
		t.Fatalf("expected diagnostics for wrapped APIError")
	}
	if diags[0].Summary() != "Avassa API error" {
		t.Fatalf("expected APIError to be unwrapped, got summary %q", diags[0].Summary())
	}
}

func TestAppendAPIError_RequestError(t *testing.T) {
	var diags diag.Diagnostics
	AppendAPIError(&diags, &avassasdk.RequestError{
		Cause: errors.New("connection refused"),
	})

	if !diags.HasError() {
		t.Fatalf("expected diagnostics for RequestError")
	}
	d := diags[0]
	if d.Summary() != "API request failed" {
		t.Fatalf("expected summary %q, got %q", "API request failed", d.Summary())
	}
	if !contains(d.Detail(), "connection refused") {
		t.Fatalf("expected detail to contain cause, got %q", d.Detail())
	}
}

func TestAppendAPIError_WrappedRequestError(t *testing.T) {
	var diags diag.Diagnostics
	wrapped := fmt.Errorf("send failed: %w", &avassasdk.RequestError{
		Cause: errors.New("timeout"),
	})

	AppendAPIError(&diags, wrapped)

	if !diags.HasError() {
		t.Fatalf("expected diagnostics for wrapped RequestError")
	}
	if diags[0].Summary() != "API request failed" {
		t.Fatalf("expected RequestError to be unwrapped, got summary %q", diags[0].Summary())
	}
}

func TestAppendAPIError_PlainError(t *testing.T) {
	var diags diag.Diagnostics
	AppendAPIError(&diags, errors.New("something unexpected"))

	if !diags.HasError() {
		t.Fatalf("expected diagnostics for plain error")
	}
	d := diags[0]
	if d.Summary() != "API request failed" {
		t.Fatalf("expected summary %q, got %q", "API request failed", d.Summary())
	}
	if !contains(d.Detail(), "something unexpected") {
		t.Fatalf("expected detail to contain error message, got %q", d.Detail())
	}
}

// contains is a helper because strings.Contains is blocked by the linter preference for dedicated tools.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		func() bool {
			for i := 0; i <= len(s)-len(substr); i++ {
				if s[i:i+len(substr)] == substr {
					return true
				}
			}
			return false
		}())
}
