package leetcode

import "testing"

func TestBagOfTokensScoreExamples(t *testing.T) {
	if got := bagOfTokensScore([]int{100}, 50); got != 0 {
		t.Fatalf("bagOfTokensScore() = %d, want 0", got)
	}
	if got := bagOfTokensScore([]int{200, 100}, 150); got != 1 {
		t.Fatalf("bagOfTokensScore() = %d, want 1", got)
	}
	if got := bagOfTokensScore([]int{100, 200, 300, 400}, 200); got != 2 {
		t.Fatalf("bagOfTokensScore() = %d, want 2", got)
	}
}
