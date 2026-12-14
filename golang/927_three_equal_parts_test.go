package leetcode

import "testing"

func TestThreeEqualPartsExamples(t *testing.T) {
	if got := threeEqualParts([]int{1, 0, 1, 0, 1}); !sameInts(got, []int{0, 3}) {
		t.Fatalf("threeEqualParts() = %v, want [0 3]", got)
	}
	if got := threeEqualParts([]int{1, 1, 0, 1, 1}); !sameInts(got, []int{-1, -1}) {
		t.Fatalf("threeEqualParts() = %v, want [-1 -1]", got)
	}
	if got := threeEqualParts([]int{1, 1, 0, 0, 1}); !sameInts(got, []int{0, 2}) {
		t.Fatalf("threeEqualParts() = %v, want [0 2]", got)
	}
}
