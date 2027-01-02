package leetcode

import "testing"

func TestFindTheCityExamples(t *testing.T) {
	if got := findTheCity(4, [][]int{{0, 1, 3}, {1, 2, 1}, {1, 3, 4}, {2, 3, 1}}, 4); got != 3 {
		t.Fatalf("findTheCity() = %d, want 3", got)
	}
	if got := findTheCity(5, [][]int{{0, 1, 2}, {0, 4, 8}, {1, 2, 3}, {1, 4, 2}, {2, 3, 1}, {3, 4, 1}}, 2); got != 0 {
		t.Fatalf("findTheCity() = %d, want 0", got)
	}
}
