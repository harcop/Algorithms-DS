package leetcode

import "testing"

func TestFindInMountainArrayExamples(t *testing.T) {
	mountain := &MountainArray{values: []int{1, 2, 3, 4, 5, 3, 1}}
	if got := findInMountainArray(3, mountain); got != 2 {
		t.Fatalf("findInMountainArray() = %d, want 2", got)
	}
	mountain = &MountainArray{values: []int{0, 1, 2, 4, 2, 1}}
	if got := findInMountainArray(3, mountain); got != -1 {
		t.Fatalf("findInMountainArray() = %d, want -1", got)
	}
}
