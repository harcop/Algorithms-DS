package leetcode

import "testing"

func TestGenerateSentencesExamples(t *testing.T) {
	got := generateSentences([][]string{{"happy", "joy"}, {"sad", "sorrow"}, {"joy", "cheerful"}}, "I am happy today but was sad yesterday")
	want := []string{
		"I am cheerful today but was sad yesterday",
		"I am cheerful today but was sorrow yesterday",
		"I am happy today but was sad yesterday",
		"I am happy today but was sorrow yesterday",
		"I am joy today but was sad yesterday",
		"I am joy today but was sorrow yesterday",
	}
	if !sameOrderedStrings(got, want) {
		t.Fatalf("generateSentences() = %v", got)
	}
	got = generateSentences([][]string{{"happy", "joy"}, {"cheerful", "glad"}}, "I am happy today but was sad yesterday")
	want = []string{"I am happy today but was sad yesterday", "I am joy today but was sad yesterday"}
	if !sameOrderedStrings(got, want) {
		t.Fatalf("generateSentences() = %v", got)
	}
}
