package leetcode

import "testing"

func TestIndexPairsExamples(t *testing.T) {
	got := indexPairs("thestoryofleetcodeandme", []string{"story", "fleet", "leetcode"})
	want := [][]int{{3, 7}, {9, 13}, {10, 17}}
	if !sameRows(got, want) {
		t.Fatalf("indexPairs() = %v, want %v", got, want)
	}
	got = indexPairs("ababa", []string{"aba", "ab"})
	want = [][]int{{0, 1}, {0, 2}, {2, 3}, {2, 4}}
	if !sameRows(got, want) {
		t.Fatalf("indexPairs() = %v, want %v", got, want)
	}
}
