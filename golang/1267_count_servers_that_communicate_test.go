package leetcode

import "testing"

func TestCountServersExamples(t *testing.T) {
	if got := countServers([][]int{{1, 0}, {0, 1}}); got != 0 {
		t.Fatalf("countServers() = %d, want 0", got)
	}
	if got := countServers([][]int{{1, 0}, {1, 1}}); got != 3 {
		t.Fatalf("countServers() = %d, want 3", got)
	}
	if got := countServers([][]int{{1, 1, 0, 0}, {0, 0, 1, 0}, {0, 0, 1, 0}, {0, 0, 0, 1}}); got != 4 {
		t.Fatalf("countServers() = %d, want 4", got)
	}
}
