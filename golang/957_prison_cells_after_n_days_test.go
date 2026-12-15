package leetcode

import "testing"

func TestPrisonAfterNDaysExamples(t *testing.T) {
	got := prisonAfterNDays([]int{0, 1, 0, 1, 1, 0, 0, 1}, 7)
	if !sameInts(got, []int{0, 0, 1, 1, 0, 0, 0, 0}) {
		t.Fatalf("prisonAfterNDays() = %v, want [0 0 1 1 0 0 0 0]", got)
	}
	got = prisonAfterNDays([]int{1, 0, 0, 1, 0, 0, 1, 0}, 1000000000)
	if !sameInts(got, []int{0, 0, 1, 1, 1, 1, 1, 0}) {
		t.Fatalf("prisonAfterNDays() = %v, want [0 0 1 1 1 1 1 0]", got)
	}
}
