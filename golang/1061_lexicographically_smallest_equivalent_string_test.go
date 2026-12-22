package leetcode

import "testing"

func TestSmallestEquivalentStringExamples(t *testing.T) {
	if got := smallestEquivalentString("parker", "morris", "parser"); got != "makkek" {
		t.Fatalf("smallestEquivalentString() = %q, want makkek", got)
	}
	if got := smallestEquivalentString("hello", "world", "hold"); got != "hdld" {
		t.Fatalf("smallestEquivalentString() = %q, want hdld", got)
	}
	if got := smallestEquivalentString("leetcode", "programs", "sourcecode"); got != "aauaaaaada" {
		t.Fatalf("smallestEquivalentString() = %q, want aauaaaaada", got)
	}
}
