package leetcode

import "testing"

func TestMaxScoreWordsExamples(t *testing.T) {
	score := []int{1, 0, 9, 5, 0, 0, 3, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if got := maxScoreWords([]string{"dog", "cat", "dad", "good"}, []byte("aacdddogoo"), score); got != 23 {
		t.Fatalf("maxScoreWords() = %d, want 23", got)
	}
	score = []int{4, 4, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 5, 0, 10}
	if got := maxScoreWords([]string{"xxxz", "ax", "bx", "cx"}, []byte("zabcxxx"), score); got != 27 {
		t.Fatalf("maxScoreWords() = %d, want 27", got)
	}
	score = []int{0, 0, 1, 1, 1, 0, 0, 0, 0, 0, 0, 1, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0}
	if got := maxScoreWords([]string{"leetcode"}, []byte("letcod"), score); got != 0 {
		t.Fatalf("maxScoreWords() = %d, want 0", got)
	}
}
