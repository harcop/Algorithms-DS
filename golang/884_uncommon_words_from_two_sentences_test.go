package leetcode

import "testing"

func TestUncommonFromSentencesExamples(t *testing.T) {
	got := uncommonFromSentences("this apple is sweet", "this apple is sour")
	want := []string{"sweet", "sour"}
	if !sameStrings(got, want) {
		t.Fatalf("uncommonFromSentences() = %v, want %v", got, want)
	}
	got = uncommonFromSentences("apple apple", "banana")
	want = []string{"banana"}
	if !sameStrings(got, want) {
		t.Fatalf("uncommonFromSentences() = %v, want %v", got, want)
	}
}
