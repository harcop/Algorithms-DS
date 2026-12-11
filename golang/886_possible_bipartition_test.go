package leetcode

import "testing"

func TestPossibleBipartitionExamples(t *testing.T) {
	if !possibleBipartition(4, [][]int{{1, 2}, {1, 3}, {1, 4}}) {
		t.Fatalf("possibleBipartition() = false, want true")
	}
	if possibleBipartition(3, [][]int{{1, 2}, {1, 3}, {2, 3}}) {
		t.Fatalf("possibleBipartition() = true, want false")
	}
	if possibleBipartition(5, [][]int{{1, 2}, {2, 3}, {3, 4}, {4, 5}, {1, 5}}) {
		t.Fatalf("possibleBipartition() = true, want false")
	}
}
