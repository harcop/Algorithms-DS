package leetcode

import "testing"

func TestCountSteppingNumbersExamples(t *testing.T) {
	got := countSteppingNumbers(0, 21)
	if !sameInts(got, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 12, 21}) {
		t.Fatalf("countSteppingNumbers(0, 21) = %v", got)
	}
	got = countSteppingNumbers(10, 15)
	if !sameInts(got, []int{10, 12}) {
		t.Fatalf("countSteppingNumbers(10, 15) = %v, want [10 12]", got)
	}
}
