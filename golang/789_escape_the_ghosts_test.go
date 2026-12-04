package leetcode

import "testing"

func TestEscapeGhostsExamples(t *testing.T) {
	if !escapeGhosts([][]int{{1, 0}, {0, 3}}, []int{0, 1}) {
		t.Fatalf("escapeGhosts() = false, want true")
	}
	if escapeGhosts([][]int{{1, 0}}, []int{2, 0}) {
		t.Fatalf("escapeGhosts() = true, want false")
	}
	if escapeGhosts([][]int{{2, 0}}, []int{1, 0}) {
		t.Fatalf("escapeGhosts() = true, want false")
	}
}
