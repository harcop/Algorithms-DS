package leetcode

import "testing"

func TestDuplicateZerosExamples(t *testing.T) {
	arr := []int{1, 0, 2, 3, 0, 4, 5, 0}
	duplicateZeros(arr)
	if !sameInts(arr, []int{1, 0, 0, 2, 3, 0, 0, 4}) {
		t.Fatalf("duplicateZeros() = %v, want [1 0 0 2 3 0 0 4]", arr)
	}
	arr = []int{1, 2, 3}
	duplicateZeros(arr)
	if !sameInts(arr, []int{1, 2, 3}) {
		t.Fatalf("duplicateZeros() = %v, want [1 2 3]", arr)
	}
}
