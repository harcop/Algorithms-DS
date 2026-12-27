package leetcode

import "testing"

func TestConnectSticksExamples(t *testing.T) {
	if got := connectSticks([]int{2, 4, 3}); got != 14 {
		t.Fatalf("connectSticks() = %d, want 14", got)
	}
	if got := connectSticks([]int{1, 8, 3, 5}); got != 30 {
		t.Fatalf("connectSticks() = %d, want 30", got)
	}
	if got := connectSticks([]int{5}); got != 0 {
		t.Fatalf("connectSticks() = %d, want 0", got)
	}
}
