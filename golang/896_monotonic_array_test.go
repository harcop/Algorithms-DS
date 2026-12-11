package leetcode

import "testing"

func TestIsMonotonicExamples(t *testing.T) {
	if !isMonotonic([]int{1, 2, 2, 3}) {
		t.Fatalf("isMonotonic() = false, want true")
	}
	if !isMonotonic([]int{6, 5, 4, 4}) {
		t.Fatalf("isMonotonic() = false, want true")
	}
	if isMonotonic([]int{1, 3, 2}) {
		t.Fatalf("isMonotonic() = true, want false")
	}
}
