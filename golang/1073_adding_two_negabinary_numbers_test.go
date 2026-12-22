package leetcode

import "testing"

func TestAddNegabinaryExamples(t *testing.T) {
	if got := addNegabinary([]int{1, 1, 1, 1, 1}, []int{1, 0, 1}); !sameInts(got, []int{1, 0, 0, 0, 0}) {
		t.Fatalf("addNegabinary() = %v, want [1 0 0 0 0]", got)
	}
	if got := addNegabinary([]int{0}, []int{0}); !sameInts(got, []int{0}) {
		t.Fatalf("addNegabinary() = %v, want [0]", got)
	}
	if got := addNegabinary([]int{0}, []int{1}); !sameInts(got, []int{1}) {
		t.Fatalf("addNegabinary() = %v, want [1]", got)
	}
}
