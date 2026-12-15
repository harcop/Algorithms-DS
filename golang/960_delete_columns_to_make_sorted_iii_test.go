package leetcode

import "testing"

func TestMinDeletionSizeIIIExamples(t *testing.T) {
	if got := minDeletionSizeIII([]string{"babca", "bbazb"}); got != 3 {
		t.Fatalf("minDeletionSizeIII() = %d, want 3", got)
	}
	if got := minDeletionSizeIII([]string{"edcba"}); got != 4 {
		t.Fatalf("minDeletionSizeIII() = %d, want 4", got)
	}
	if got := minDeletionSizeIII([]string{"ghi", "def", "abc"}); got != 0 {
		t.Fatalf("minDeletionSizeIII() = %d, want 0", got)
	}
}
