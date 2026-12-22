package leetcode

import "testing"

func TestNumTilePossibilitiesExamples(t *testing.T) {
	if got := numTilePossibilities("AAB"); got != 8 {
		t.Fatalf("numTilePossibilities() = %d, want 8", got)
	}
	if got := numTilePossibilities("AAABBC"); got != 188 {
		t.Fatalf("numTilePossibilities() = %d, want 188", got)
	}
	if got := numTilePossibilities("V"); got != 1 {
		t.Fatalf("numTilePossibilities() = %d, want 1", got)
	}
}
