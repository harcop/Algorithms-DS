package leetcode

import "testing"

func TestCheckStraightLineExamples(t *testing.T) {
	if !checkStraightLine([][]int{{1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 7}}) {
		t.Fatal("checkStraightLine() = false, want true")
	}
	if checkStraightLine([][]int{{1, 1}, {2, 2}, {3, 4}, {4, 5}, {5, 6}, {7, 7}}) {
		t.Fatal("checkStraightLine() = true, want false")
	}
}
