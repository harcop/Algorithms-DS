package leetcode

import "testing"

func TestReplaceElementsExamples(t *testing.T) {
	if got := replaceElements([]int{17, 18, 5, 4, 6, 1}); !sameInts(got, []int{18, 6, 6, 6, 1, -1}) {
		t.Fatalf("replaceElements() = %v, want [18 6 6 6 1 -1]", got)
	}
	if got := replaceElements([]int{400}); !sameInts(got, []int{-1}) {
		t.Fatalf("replaceElements() = %v, want [-1]", got)
	}
}
