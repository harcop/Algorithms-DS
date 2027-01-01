package leetcode

import "testing"

func TestFindBestValueExamples(t *testing.T) {
	if got := findBestValue([]int{4, 9, 3}, 10); got != 3 {
		t.Fatalf("findBestValue() = %d, want 3", got)
	}
	if got := findBestValue([]int{2, 3, 5}, 10); got != 5 {
		t.Fatalf("findBestValue() = %d, want 5", got)
	}
	if got := findBestValue([]int{60864, 25176, 27249, 21296, 20204}, 56803); got != 11361 {
		t.Fatalf("findBestValue() = %d, want 11361", got)
	}
}
