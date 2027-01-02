package ptr

import "testing"

func TestRedReceiptNilComparison(t *testing.T) {
	if got := ValEquals[int](nil, 7); got {
		t.Fatalf("ValEquals(nil, 7) = %v, want false", got)
	}
}

// This fixture is used by the fork-only RedReceipt experiment.
