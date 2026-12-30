package leetcode

import "testing"

func TestTransformArrayExamples(t *testing.T) {
	if got := transformArray([]int{6, 2, 3, 4}); !sameInts(got, []int{6, 3, 3, 4}) {
		t.Fatalf("transformArray() = %v, want [6 3 3 4]", got)
	}
	if got := transformArray([]int{1, 6, 3, 4, 3, 5}); !sameInts(got, []int{1, 4, 4, 4, 4, 5}) {
		t.Fatalf("transformArray() = %v, want [1 4 4 4 4 5]", got)
	}
}
