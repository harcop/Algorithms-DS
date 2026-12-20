package leetcode

import "testing"

func TestVideoStitchingExamples(t *testing.T) {
	if got := videoStitching([][]int{{0, 2}, {4, 6}, {8, 10}, {1, 9}, {1, 5}, {5, 9}}, 10); got != 3 {
		t.Fatalf("videoStitching() = %d, want 3", got)
	}
	if got := videoStitching([][]int{{0, 1}, {1, 2}}, 5); got != -1 {
		t.Fatalf("videoStitching() = %d, want -1", got)
	}
	clips := [][]int{{0, 1}, {6, 8}, {0, 2}, {5, 6}, {0, 4}, {0, 3}, {6, 7}, {1, 3}, {4, 7}, {1, 4}, {2, 5}, {2, 6}, {3, 4}, {4, 5}, {5, 7}, {6, 9}}
	if got := videoStitching(clips, 9); got != 3 {
		t.Fatalf("videoStitching() = %d, want 3", got)
	}
}
