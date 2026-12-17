package leetcode

import "testing"

func TestNumSquarefulPermsExamples(t *testing.T) {
	if got := numSquarefulPerms([]int{1, 17, 8}); got != 2 {
		t.Fatalf("numSquarefulPerms() = %d, want 2", got)
	}
	if got := numSquarefulPerms([]int{2, 2, 2}); got != 1 {
		t.Fatalf("numSquarefulPerms() = %d, want 1", got)
	}
}
