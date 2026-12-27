package leetcode

import "testing"

func TestCountLettersExamples(t *testing.T) {
	if got := countLetters("aaaba"); got != 8 {
		t.Fatalf("countLetters() = %d, want 8", got)
	}
	if got := countLetters("aaaaaaaaaa"); got != 55 {
		t.Fatalf("countLetters() = %d, want 55", got)
	}
}
