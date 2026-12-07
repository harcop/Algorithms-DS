package leetcode

import "testing"

func TestFlipAndInvertImageExamples(t *testing.T) {
	got := flipAndInvertImage([][]int{{1, 1, 0}, {1, 0, 1}, {0, 0, 0}})
	want := [][]int{{1, 0, 0}, {0, 1, 0}, {1, 1, 1}}
	if !sameMatrix(got, want) {
		t.Fatalf("flipAndInvertImage() = %v, want %v", got, want)
	}
	got = flipAndInvertImage([][]int{{1, 1, 0, 0}, {1, 0, 0, 1}, {0, 1, 1, 1}, {1, 0, 1, 0}})
	want = [][]int{{1, 1, 0, 0}, {0, 1, 1, 0}, {0, 0, 0, 1}, {1, 0, 1, 0}}
	if !sameMatrix(got, want) {
		t.Fatalf("flipAndInvertImage() = %v, want %v", got, want)
	}
}
