package leetcode

import "testing"

func TestFindAndReplacePatternExample(t *testing.T) {
	words := []string{"abc", "deq", "mee", "aqq", "dkd", "ccc"}
	got := findAndReplacePattern(words, "abb")
	want := []string{"mee", "aqq"}
	if len(got) != len(want) {
		t.Fatalf("findAndReplacePattern() = %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("findAndReplacePattern() = %v, want %v", got, want)
		}
	}
}
