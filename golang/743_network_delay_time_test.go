package leetcode

import "testing"

func TestNetworkDelayTimeExamples(t *testing.T) {
	times := [][]int{{2, 1, 1}, {2, 3, 1}, {3, 4, 1}}
	if got := networkDelayTime(times, 4, 2); got != 2 {
		t.Fatalf("networkDelayTime() = %d, want 2", got)
	}
	if got := networkDelayTime([][]int{{1, 2, 1}}, 2, 2); got != -1 {
		t.Fatalf("networkDelayTime() = %d, want -1", got)
	}
}
