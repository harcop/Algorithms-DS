package leetcode

import "testing"

func TestArrayRankTransformExamples(t *testing.T) {
	if got := arrayRankTransform([]int{40, 10, 20, 30}); !sameInts(got, []int{4, 1, 2, 3}) {
		t.Fatalf("arrayRankTransform() = %v, want [4 1 2 3]", got)
	}
	if got := arrayRankTransform([]int{100, 100, 100}); !sameInts(got, []int{1, 1, 1}) {
		t.Fatalf("arrayRankTransform() = %v, want [1 1 1]", got)
	}
	if got := arrayRankTransform([]int{37, 12, 28, 9, 100, 56, 80, 5, 12}); !sameInts(got, []int{5, 3, 4, 2, 8, 6, 7, 1, 3}) {
		t.Fatalf("arrayRankTransform() = %v, want [5 3 4 2 8 6 7 1 3]", got)
	}
}
