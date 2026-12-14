package leetcode

import "testing"

func TestThreeSumMultiExamples(t *testing.T) {
	if got := threeSumMulti([]int{1, 1, 2, 2, 3, 3, 4, 4, 5, 5}, 8); got != 20 {
		t.Fatalf("threeSumMulti() = %d, want 20", got)
	}
	if got := threeSumMulti([]int{1, 1, 2, 2, 2, 2}, 5); got != 12 {
		t.Fatalf("threeSumMulti() = %d, want 12", got)
	}
}
