package leetcode

import "testing"

func TestMakeConnectedExamples(t *testing.T) {
	if got := makeConnected(4, [][]int{{0, 1}, {0, 2}, {1, 2}}); got != 1 {
		t.Fatalf("makeConnected() = %d, want 1", got)
	}
	if got := makeConnected(6, [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 2}, {1, 3}}); got != 2 {
		t.Fatalf("makeConnected() = %d, want 2", got)
	}
	if got := makeConnected(6, [][]int{{0, 1}, {0, 2}, {0, 3}, {1, 2}}); got != -1 {
		t.Fatalf("makeConnected() = %d, want -1", got)
	}
}
