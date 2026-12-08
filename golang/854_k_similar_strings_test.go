package leetcode

import "testing"

func TestKSimilarityExamples(t *testing.T) {
	if got := kSimilarity("ab", "ba"); got != 1 {
		t.Fatalf("kSimilarity() = %d, want 1", got)
	}
	if got := kSimilarity("abc", "bca"); got != 2 {
		t.Fatalf("kSimilarity() = %d, want 2", got)
	}
	if got := kSimilarity("abac", "baca"); got != 2 {
		t.Fatalf("kSimilarity() = %d, want 2", got)
	}
}
