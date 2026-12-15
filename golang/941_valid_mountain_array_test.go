package leetcode

import "testing"

func TestValidMountainArrayExamples(t *testing.T) {
	if validMountainArray([]int{2, 1}) {
		t.Fatal("validMountainArray([2 1]) = true, want false")
	}
	if validMountainArray([]int{3, 5, 5}) {
		t.Fatal("validMountainArray([3 5 5]) = true, want false")
	}
	if !validMountainArray([]int{0, 3, 2, 1}) {
		t.Fatal("validMountainArray([0 3 2 1]) = false, want true")
	}
}
