package leetcode

import "testing"

func TestEarliestAcqExamples(t *testing.T) {
	logs := [][]int{{20190101, 0, 1}, {20190104, 3, 4}, {20190107, 2, 3}, {20190211, 1, 5}, {20190224, 2, 4}, {20190301, 0, 3}, {20190312, 1, 2}, {20190322, 4, 5}}
	if got := earliestAcq(logs, 6); got != 20190301 {
		t.Fatalf("earliestAcq() = %d, want 20190301", got)
	}
	if got := earliestAcq([][]int{{0, 2, 0}, {1, 0, 1}, {3, 0, 3}, {4, 1, 2}, {7, 3, 1}}, 4); got != 3 {
		t.Fatalf("earliestAcq() = %d, want 3", got)
	}
}
