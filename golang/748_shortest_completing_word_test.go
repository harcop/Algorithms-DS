package leetcode

import "testing"

func TestShortestCompletingWordExamples(t *testing.T) {
	words := []string{"step", "steps", "stripe", "stepple"}
	if got := shortestCompletingWord("1s3 PSt", words); got != "steps" {
		t.Fatalf("shortestCompletingWord() = %q, want steps", got)
	}
	words = []string{"looks", "pest", "stew", "show"}
	if got := shortestCompletingWord("1s3 456", words); got != "pest" {
		t.Fatalf("shortestCompletingWord() = %q, want pest", got)
	}
}
