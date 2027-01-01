package leetcode

import "testing"

func TestMinFlipsExamples(t *testing.T) {
	if got := minFlips([][]int{{0, 0}, {0, 1}}); got != 3 {
		t.Fatalf("minFlips() = %d, want 3", got)
	}
	if got := minFlips([][]int{{0}}); got != 0 {
		t.Fatalf("minFlips() = %d, want 0", got)
	}
	if got := minFlips([][]int{{1, 0, 0}, {1, 0, 0}}); got != -1 {
		t.Fatalf("minFlips() = %d, want -1", got)
	}
}
