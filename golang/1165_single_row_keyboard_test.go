package leetcode

import "testing"

func TestCalculateTimeExamples(t *testing.T) {
	if got := calculateTime("abcdefghijklmnopqrstuvwxyz", "cba"); got != 4 {
		t.Fatalf("calculateTime() = %d, want 4", got)
	}
	if got := calculateTime("pqrstuvwxyzabcdefghijklmno", "leetcode"); got != 73 {
		t.Fatalf("calculateTime() = %d, want 73", got)
	}
}
