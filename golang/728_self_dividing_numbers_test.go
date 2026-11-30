package leetcode

import "testing"

func TestSelfDividingNumbersExample(t *testing.T) {
	got := selfDividingNumbers(1, 22)
	want := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 11, 12, 15, 22}
	if !sameInts(got, want) {
		t.Fatalf("selfDividingNumbers() = %v, want %v", got, want)
	}
}
