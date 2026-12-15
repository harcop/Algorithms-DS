package leetcode

import "testing"

func TestMinDeletionSizeExamples(t *testing.T) {
	if got := minDeletionSize([]string{"cba", "daf", "ghi"}); got != 1 {
		t.Fatalf("minDeletionSize() = %d, want 1", got)
	}
	if got := minDeletionSize([]string{"a", "b"}); got != 0 {
		t.Fatalf("minDeletionSize() = %d, want 0", got)
	}
	if got := minDeletionSize([]string{"zyx", "wvu", "tsr"}); got != 3 {
		t.Fatalf("minDeletionSize() = %d, want 3", got)
	}
}
