package leetcode

import "testing"

func TestNumTilingsExamples(t *testing.T) {
	if got := numTilings(1); got != 1 {
		t.Fatalf("numTilings(1) = %d, want 1", got)
	}
	if got := numTilings(3); got != 5 {
		t.Fatalf("numTilings(3) = %d, want 5", got)
	}
}
