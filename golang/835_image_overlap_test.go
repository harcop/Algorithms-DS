package leetcode

import "testing"

func TestLargestOverlapExample(t *testing.T) {
	img1 := [][]int{{1, 1, 0}, {0, 1, 0}, {0, 1, 0}}
	img2 := [][]int{{0, 0, 0}, {0, 1, 1}, {0, 0, 1}}
	if got := largestOverlap(img1, img2); got != 3 {
		t.Fatalf("largestOverlap() = %d, want 3", got)
	}
}
