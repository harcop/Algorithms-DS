package leetcode

import "testing"

func TestCarPoolingExamples(t *testing.T) {
	if carPooling([][]int{{2, 1, 5}, {3, 3, 7}}, 4) {
		t.Fatal("carPooling() = true, want false")
	}
	if !carPooling([][]int{{2, 1, 5}, {3, 3, 7}}, 5) {
		t.Fatal("carPooling() = false, want true")
	}
}
