package leetcode

import "testing"

func TestFloodFillExample(t *testing.T) {
	image := [][]int{{1, 1, 1}, {1, 1, 0}, {1, 0, 1}}
	got := floodFill(image, 1, 1, 2)
	want := [][]int{{2, 2, 2}, {2, 2, 0}, {2, 0, 1}}
	if !sameMatrix(got, want) {
		t.Fatalf("floodFill() = %v, want %v", got, want)
	}
}
