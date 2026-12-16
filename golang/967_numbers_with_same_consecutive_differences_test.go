package leetcode

import "testing"

func TestNumsSameConsecDiffExamples(t *testing.T) {
	got := numsSameConsecDiff(3, 7)
	want := []int{181, 292, 707, 818, 929}
	if !sameInts(got, want) {
		t.Fatalf("numsSameConsecDiff(3, 7) = %v, want %v", got, want)
	}
	got = numsSameConsecDiff(2, 1)
	want = []int{10, 12, 21, 23, 32, 34, 43, 45, 54, 56, 65, 67, 76, 78, 87, 89, 98}
	if !sameInts(got, want) {
		t.Fatalf("numsSameConsecDiff(2, 1) = %v, want %v", got, want)
	}
}
