package leetcode

import "testing"

func TestLargeGroupPositionsExamples(t *testing.T) {
	got := largeGroupPositions("abbxxxxzzy")
	want := [][]int{{3, 6}}
	if !sameMatrix(got, want) {
		t.Fatalf("largeGroupPositions() = %v, want %v", got, want)
	}
	if got := largeGroupPositions("abc"); len(got) != 0 {
		t.Fatalf("largeGroupPositions() = %v, want none", got)
	}
	got = largeGroupPositions("abcdddeeeeaabbbcd")
	want = [][]int{{3, 5}, {6, 9}, {12, 14}}
	if !sameMatrix(got, want) {
		t.Fatalf("largeGroupPositions() = %v, want %v", got, want)
	}
}
