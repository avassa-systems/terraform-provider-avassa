package provider

import (
	"context"
	"testing"
)

// TestRoundtripRegistry runs every resource's planToSDK → stateFromSDK on a
// zero-value plan as a named subtest, giving readable failure output.
func TestRoundtripRegistry(t *testing.T) {
	ctx := context.Background()
	for _, tc := range roundtripRegistry {
		t.Run(tc.name, func(t *testing.T) {
			plan := tc.empty()
			sdk, diags := tc.planToSDK(ctx, plan)
			if diags.HasError() {
				t.Skipf("zero-value plan not valid: %v", diags)
			}
			if sdk == nil {
				t.Fatal("planToSDK returned nil for zero-value plan")
			}
			_, diags = tc.stateFromSDK(ctx, sdk)
			if diags.HasError() {
				t.Fatalf("stateFromSDK failed: %v", diags)
			}
		})
	}
}

// FuzzGenericRoundtrip verifies that every resource's planToSDK → stateFromSDK
// does not fail. The fuzzer selects a resource by index, converts an empty plan
// to the SDK type and back, and checks that no error diagnostics are produced.
// It does not compare the resulting state with the plan.
func FuzzGenericRoundtrip(f *testing.F) {
	for i := range roundtripRegistry {
		f.Add(uint(i))
	}
	f.Fuzz(func(t *testing.T, idx uint) {
		if len(roundtripRegistry) == 0 {
			return
		}
		tc := roundtripRegistry[idx%uint(len(roundtripRegistry))]
		ctx := context.Background()

		plan := tc.empty()
		sdk, diags := tc.planToSDK(ctx, plan)
		if diags.HasError() {
			t.Skipf("%s: zero-value plan not valid: %v", tc.name, diags)
		}
		if sdk == nil {
			t.Fatalf("%s: planToSDK returned nil for zero-value plan", tc.name)
		}
		_, diags = tc.stateFromSDK(ctx, sdk)
		if diags.HasError() {
			t.Fatalf("%s: stateFromSDK failed on SDK object from zero-value plan: %v", tc.name, diags)
		}
	})
}
