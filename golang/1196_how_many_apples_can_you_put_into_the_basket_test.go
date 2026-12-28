package leetcode

import "testing"

func TestMaxNumberOfApplesExamples(t *testing.T) {
	if got := maxNumberOfApples([]int{100, 200, 150, 1000}); got != 4 {
		t.Fatalf("maxNumberOfApples() = %d, want 4", got)
	}
	if got := maxNumberOfApples([]int{900, 950, 800, 1000, 700, 800}); got != 5 {
		t.Fatalf("maxNumberOfApples() = %d, want 5", got)
	}
}
