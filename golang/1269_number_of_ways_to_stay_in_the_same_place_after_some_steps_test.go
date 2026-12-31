package leetcode

import "testing"

func TestNumWaysStayExamples(t *testing.T) {
	if got := numWaysStay(3, 2); got != 4 {
		t.Fatalf("numWaysStay(3, 2) = %d, want 4", got)
	}
	if got := numWaysStay(2, 4); got != 2 {
		t.Fatalf("numWaysStay(2, 4) = %d, want 2", got)
	}
	if got := numWaysStay(4, 2); got != 8 {
		t.Fatalf("numWaysStay(4, 2) = %d, want 8", got)
	}
}
