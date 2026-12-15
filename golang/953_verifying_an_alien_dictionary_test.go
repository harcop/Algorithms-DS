package leetcode

import "testing"

func TestIsAlienSortedExamples(t *testing.T) {
	if !isAlienSorted([]string{"hello", "leetcode"}, "hlabcdefgijkmnopqrstuvwxyz") {
		t.Fatal("isAlienSorted(hello, leetcode) = false, want true")
	}
	if isAlienSorted([]string{"word", "world", "row"}, "worldabcefghijkmnpqstuvxyz") {
		t.Fatal("isAlienSorted(word, world, row) = true, want false")
	}
	if isAlienSorted([]string{"apple", "app"}, "abcdefghijklmnopqrstuvwxyz") {
		t.Fatal("isAlienSorted(apple, app) = true, want false")
	}
}
