package leetcode

import "testing"

func TestFindOcurrencesExamples(t *testing.T) {
	if got := findOcurrences("alice is a good girl she is a good student", "a", "good"); !sameOrderedStrings(got, []string{"girl", "student"}) {
		t.Fatalf("findOcurrences() = %v, want [girl student]", got)
	}
	if got := findOcurrences("we will we will rock you", "we", "will"); !sameOrderedStrings(got, []string{"we", "rock"}) {
		t.Fatalf("findOcurrences() = %v, want [we rock]", got)
	}
}
