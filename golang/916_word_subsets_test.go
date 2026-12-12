package leetcode

import "testing"

func TestWordSubsetsExamples(t *testing.T) {
	words1 := []string{"amazon", "apple", "facebook", "google", "leetcode"}
	got := wordSubsets(words1, []string{"e", "o"})
	want := []string{"facebook", "google", "leetcode"}
	if !sameStrings(got, want) {
		t.Fatalf("wordSubsets() = %v, want %v", got, want)
	}
	got = wordSubsets(words1, []string{"l", "e"})
	want = []string{"apple", "google", "leetcode"}
	if !sameStrings(got, want) {
		t.Fatalf("wordSubsets() = %v, want %v", got, want)
	}
}
