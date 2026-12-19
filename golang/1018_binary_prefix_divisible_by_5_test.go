package leetcode

import "testing"

func TestPrefixesDivBy5Examples(t *testing.T) {
	got := prefixesDivBy5([]int{0, 1, 1})
	if !sameBools(got, []bool{true, false, false}) {
		t.Fatalf("prefixesDivBy5() = %v, want [true false false]", got)
	}
	got = prefixesDivBy5([]int{1, 1, 1, 0, 1})
	if !sameBools(got, []bool{false, false, false, false, false}) {
		t.Fatalf("prefixesDivBy5() = %v, want all false", got)
	}
}

func sameBools(got, want []bool) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range want {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
