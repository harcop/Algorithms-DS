package leetcode

import "testing"

func TestBoldWordsExample(t *testing.T) {
	got := boldWords([]string{"ab", "bc"}, "aabcd")
	if got != "a<b>abc</b>d" {
		t.Fatalf("boldWords() = %q, want a<b>abc</b>d", got)
	}
}
