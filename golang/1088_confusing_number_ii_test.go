package leetcode

import "testing"

func TestConfusingNumberIIExamples(t *testing.T) {
	if got := confusingNumberII(20); got != 6 {
		t.Fatalf("confusingNumberII() = %d, want 6", got)
	}
	if got := confusingNumberII(100); got != 19 {
		t.Fatalf("confusingNumberII() = %d, want 19", got)
	}
}
