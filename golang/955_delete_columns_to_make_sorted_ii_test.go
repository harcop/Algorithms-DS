package leetcode

import "testing"

func TestMinDeletionSizeIIExamples(t *testing.T) {
	if got := minDeletionSizeII([]string{"ca", "bb", "ac"}); got != 1 {
		t.Fatalf("minDeletionSizeII() = %d, want 1", got)
	}
	if got := minDeletionSizeII([]string{"xc", "yb", "za"}); got != 0 {
		t.Fatalf("minDeletionSizeII() = %d, want 0", got)
	}
	if got := minDeletionSizeII([]string{"zyx", "wvu", "tsr"}); got != 3 {
		t.Fatalf("minDeletionSizeII() = %d, want 3", got)
	}
}
