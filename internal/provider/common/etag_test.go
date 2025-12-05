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

type testPrivateState struct {
	store map[string][]byte
}

func newTestPrivateState() *testPrivateState {
	return &testPrivateState{store: make(map[string][]byte)}
}

func (t *testPrivateState) GetKey(_ context.Context, key string) ([]byte, diag.Diagnostics) {
	return t.store[key], nil
}

func (t *testPrivateState) SetKey(_ context.Context, key string, value []byte) diag.Diagnostics {
	if value == nil {
		delete(t.store, key)
		return nil
	}

	if t.store == nil {
		t.store = make(map[string][]byte)
	}

	buffer := make([]byte, len(value))
	copy(buffer, value)
	t.store[key] = buffer

	return nil
}
