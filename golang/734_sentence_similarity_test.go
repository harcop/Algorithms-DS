package leetcode

import "testing"

func TestAreSentencesSimilarExamples(t *testing.T) {
	first := []string{"great", "acting", "skills"}
	second := []string{"fine", "drama", "talent"}
	pairs := [][]string{{"great", "fine"}, {"acting", "drama"}, {"skills", "talent"}}
	if !areSentencesSimilar(first, second, pairs) {
		t.Fatal("areSentencesSimilar() = false, want true")
	}
	if areSentencesSimilar([]string{"great"}, []string{"great", "skills"}, nil) {
		t.Fatal("areSentencesSimilar() = true, want false")
	}
}
