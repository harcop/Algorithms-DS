package leetcode

import "testing"

func TestMaxTurbulenceSizeExamples(t *testing.T) {
	if got := maxTurbulenceSize([]int{9, 4, 2, 10, 7, 8, 8, 1, 9}); got != 5 {
		t.Fatalf("maxTurbulenceSize() = %d, want 5", got)
	}
	if got := maxTurbulenceSize([]int{4, 8, 12, 16}); got != 2 {
		t.Fatalf("maxTurbulenceSize() = %d, want 2", got)
	}
	if got := maxTurbulenceSize([]int{100}); got != 1 {
		t.Fatalf("maxTurbulenceSize() = %d, want 1", got)
	}
}
