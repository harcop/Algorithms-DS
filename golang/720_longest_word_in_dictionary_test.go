package leetcode

import "testing"

func TestLongestWordExamples(t *testing.T) {
	if got := longestWord([]string{"w", "wo", "wor", "worl", "world"}); got != "world" {
		t.Fatalf("longestWord() = %q, want world", got)
	}
	got := longestWord([]string{"a", "banana", "app", "appl", "ap", "apply", "apple"})
	if got != "apple" {
		t.Fatalf("longestWord() = %q, want apple", got)
	}
}
