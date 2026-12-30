package leetcode

import "testing"

func TestTreeDiameterExamples(t *testing.T) {
	if got := treeDiameter([][]int{{0, 1}, {0, 2}}); got != 2 {
		t.Fatalf("treeDiameter() = %d, want 2", got)
	}
	if got := treeDiameter([][]int{{0, 1}, {1, 2}, {2, 3}, {1, 4}, {4, 5}}); got != 4 {
		t.Fatalf("treeDiameter() = %d, want 4", got)
	}
}
