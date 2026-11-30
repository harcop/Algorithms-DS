package leetcode

import "testing"

func TestAreSentencesSimilarTwoExample(t *testing.T) {
	first := []string{"great", "acting", "skills"}
	second := []string{"fine", "drama", "talent"}
	pairs := [][]string{{"great", "good"}, {"fine", "good"}, {"acting", "drama"}, {"skills", "talent"}}
	if !areSentencesSimilarTwo(first, second, pairs) {
		t.Fatal("areSentencesSimilarTwo() = false, want true")
	}
	if areSentencesSimilarTwo([]string{"great"}, []string{"doubleplus"}, nil) {
		t.Fatal("areSentencesSimilarTwo() = true, want false")
	}
}
