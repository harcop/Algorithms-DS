package leetcode

import "testing"

func TestShortestToCharExample(t *testing.T) {
	got := shortestToChar("loveleetcode", 'e')
	want := []int{3, 2, 1, 0, 1, 0, 0, 1, 2, 2, 1, 0}
	if !sameInts(got, want) {
		t.Fatalf("shortestToChar() = %v, want %v", got, want)
	}
}
