package leetcode

import "testing"

func TestFindNumOfValidWordsExamples(t *testing.T) {
	got := findNumOfValidWords(
		[]string{"aaaa", "asas", "able", "ability", "actt", "actor", "access"},
		[]string{"aboveyz", "abrodyz", "abslute", "absoryz", "actresz", "gaswxyz"},
	)
	if !sameInts(got, []int{1, 1, 3, 2, 4, 0}) {
		t.Fatalf("findNumOfValidWords() = %v, want [1 1 3 2 4 0]", got)
	}
	got = findNumOfValidWords(
		[]string{"apple", "pleas", "please"},
		[]string{"aelwxyz", "aelpxyz", "aelpsxy", "saelpxy", "xaelpsy"},
	)
	if !sameInts(got, []int{0, 1, 3, 2, 0}) {
		t.Fatalf("findNumOfValidWords() = %v, want [0 1 3 2 0]", got)
	}
}
