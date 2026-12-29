package leetcode

import "testing"

func TestMinCostToMoveChipsExamples(t *testing.T) {
	for _, c := range []struct {
		position []int
		want     int
	}{
		{[]int{1, 2, 3}, 1},
		{[]int{2, 2, 2, 3, 3}, 2},
		{[]int{1, 1000000000}, 1},
	} {
		if got := minCostToMoveChips(c.position); got != c.want {
			t.Fatalf("minCostToMoveChips(%v) = %d, want %d", c.position, got, c.want)
		}
	}
}
