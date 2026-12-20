package leetcode

import "testing"

func TestStreamCheckerExample(t *testing.T) {
	checker := NewStreamChecker([]string{"cd", "f", "kl"})
	letters := []byte{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l'}
	want := []bool{false, false, false, true, false, true, false, false, false, false, false, true}
	got := make([]bool, len(letters))
	for i, letter := range letters {
		got[i] = checker.Query(letter)
	}
	if !sameBools(got, want) {
		t.Fatalf("StreamChecker = %v, want %v", got, want)
	}
}
