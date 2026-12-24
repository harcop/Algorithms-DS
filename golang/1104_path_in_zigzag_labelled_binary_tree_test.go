package leetcode

import "testing"

func TestPathInZigZagTreeExamples(t *testing.T) {
	if got := pathInZigZagTree(14); !sameInts(got, []int{1, 3, 4, 14}) {
		t.Fatalf("pathInZigZagTree() = %v, want [1 3 4 14]", got)
	}
	if got := pathInZigZagTree(26); !sameInts(got, []int{1, 2, 6, 10, 26}) {
		t.Fatalf("pathInZigZagTree() = %v, want [1 2 6 10 26]", got)
	}
}
