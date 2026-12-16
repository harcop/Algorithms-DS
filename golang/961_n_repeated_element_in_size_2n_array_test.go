package leetcode

import "testing"

func TestRepeatedNTimesExamples(t *testing.T) {
	if got := repeatedNTimes([]int{1, 2, 3, 3}); got != 3 {
		t.Fatalf("repeatedNTimes() = %d, want 3", got)
	}
	if got := repeatedNTimes([]int{2, 1, 2, 5, 3, 2}); got != 2 {
		t.Fatalf("repeatedNTimes() = %d, want 2", got)
	}
	if got := repeatedNTimes([]int{5, 1, 5, 2, 5, 3, 5, 4}); got != 5 {
		t.Fatalf("repeatedNTimes() = %d, want 5", got)
	}
}
