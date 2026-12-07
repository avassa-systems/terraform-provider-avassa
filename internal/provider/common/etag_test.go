package common

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
)

func TestReadETagFromPrivateReturnsTrimmedValue(t *testing.T) {
	ctx := context.Background()
	state := newTestPrivateState()
	state.store["etag"] = []byte(`"  etag-value  "`)

	var diags diag.Diagnostics
	got := ReadETagFromPrivate(ctx, state, &diags)
	if got != "etag-value" {
		t.Fatalf("expected trimmed etag-value, got %q", got)
	}
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

func TestReadETagFromPrivateReturnsEmptyWhenMissing(t *testing.T) {
	ctx := context.Background()
	state := newTestPrivateState()

	var diags diag.Diagnostics
	got := ReadETagFromPrivate(ctx, state, &diags)
	if got != "" {
		t.Fatalf("expected empty string when no etag stored, got %q", got)
	}
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

func TestReadETagFromPrivateHandlesInvalidJSON(t *testing.T) {
	ctx := context.Background()
	state := newTestPrivateState()
	state.store["etag"] = []byte(`not-json`)

	var diags diag.Diagnostics
	got := ReadETagFromPrivate(ctx, state, &diags)
	if got != "" {
		t.Fatalf("expected empty string when JSON invalid, got %q", got)
	}
	if !diags.HasError() {
		t.Fatalf("expected diagnostics for invalid JSON")
	}
}

func TestReadETagFromPrivateWithNilDiagnostics(t *testing.T) {
	ctx := context.Background()
	state := newTestPrivateState()
	state.store["etag"] = []byte(`"etag"`)

	if got := ReadETagFromPrivate(ctx, state, nil); got != "etag" {
		t.Fatalf("expected to read etag without diagnostics, got %q", got)
	}
}

func TestReadETagFromPrivateWithNilPrivate(t *testing.T) {
	ctx := context.Background()

	var diags diag.Diagnostics
	got := ReadETagFromPrivate(ctx, nil, &diags)
	if got != "" {
		t.Fatalf("expected empty string for nil private state, got %q", got)
	}
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

func TestWriteETagToPrivateStoresEncodedValue(t *testing.T) {
	ctx := context.Background()
	state := newTestPrivateState()

	var diags diag.Diagnostics
	WriteETagToPrivate(ctx, state, "  value  ", &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}

	raw, ok := state.store["etag"]
	if !ok {
		t.Fatalf("expected etag to be stored")
	}

	var stored string
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("failed to decode stored etag: %v", err)
	}
	if stored != "value" {
		t.Fatalf("expected stored value to be trimmed, got %q", stored)
	}
}

func TestWriteETagToPrivateClearsWhenEmpty(t *testing.T) {
	ctx := context.Background()
	state := newTestPrivateState()
	state.store["etag"] = []byte(`"existing"`)

	var diags diag.Diagnostics
	WriteETagToPrivate(ctx, state, " \t", &diags)

	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if _, ok := state.store["etag"]; ok {
		t.Fatalf("expected etag entry to be cleared")
	}
}

func TestWriteETagToPrivateWithNilDiagnostics(t *testing.T) {
	ctx := context.Background()
	state := newTestPrivateState()

	WriteETagToPrivate(ctx, state, "etag", nil)

	raw, ok := state.store["etag"]
	if !ok {
		t.Fatalf("expected etag to be stored even without diagnostics")
	}

	var stored string
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("failed to decode stored etag: %v", err)
	}
	if stored != "etag" {
		t.Fatalf("expected stored value to equal etag, got %q", stored)
	}
}

func TestWriteETagToPrivateWithNilPrivate(t *testing.T) {
	ctx := context.Background()

	var diags diag.Diagnostics
	WriteETagToPrivate(ctx, nil, "etag", &diags) // must not panic
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
}

func TestRoundtripETag(t *testing.T) {
	ctx := context.Background()
	state := newTestPrivateState()

	want := "W/\"abc-123\""

	var diags diag.Diagnostics
	WriteETagToPrivate(ctx, state, want, &diags)
	if diags.HasError() {
		t.Fatalf("write diagnostics: %v", diags)
	}

	got := ReadETagFromPrivate(ctx, state, &diags)
	if diags.HasError() {
		t.Fatalf("read diagnostics: %v", diags)
	}
	if got != want {
		t.Fatalf("roundtrip mismatch: wrote %q, read %q", want, got)
	}
}

// testPrivateState is an in-memory implementation of PrivateStateReader and PrivateStateWriter.
type testPrivateState struct {
	store map[string][]byte
}

func newTestPrivateState() *testPrivateState {
	return &testPrivateState{store: make(map[string][]byte)}
}

func (s *testPrivateState) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return s.store[key], nil
}

func (s *testPrivateState) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	if value == nil {
		delete(s.store, key)
		return nil
	}
	buf := make([]byte, len(value))
	copy(buf, value)
	s.store[key] = buf
	return nil
}
