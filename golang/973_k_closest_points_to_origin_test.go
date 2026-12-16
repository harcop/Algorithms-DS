package leetcode

import "testing"

func TestKClosestExamples(t *testing.T) {
	got := kClosest([][]int{{1, 3}, {-2, 2}}, 1)
	if len(got) != 1 || got[0][0] != -2 || got[0][1] != 2 {
		t.Fatalf("kClosest() = %v, want [[-2 2]]", got)
	}
	got = kClosest([][]int{{3, 3}, {5, -1}, {-2, 4}}, 2)
	if !samePoints(got, [][]int{{3, 3}, {-2, 4}}) {
		t.Fatalf("kClosest() = %v, want [[3 3] [-2 4]]", got)
	}
}
