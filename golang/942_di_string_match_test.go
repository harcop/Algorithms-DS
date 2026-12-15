package leetcode

import "testing"

func TestDIStringMatchExamples(t *testing.T) {
	if got := diStringMatch("IDID"); !sameInts(got, []int{0, 4, 1, 3, 2}) {
		t.Fatalf("diStringMatch(IDID) = %v, want [0 4 1 3 2]", got)
	}
	if got := diStringMatch("III"); !sameInts(got, []int{0, 1, 2, 3}) {
		t.Fatalf("diStringMatch(III) = %v, want [0 1 2 3]", got)
	}
	if got := diStringMatch("DDI"); !sameInts(got, []int{3, 2, 0, 1}) {
		t.Fatalf("diStringMatch(DDI) = %v, want [3 2 0 1]", got)
	}
}
