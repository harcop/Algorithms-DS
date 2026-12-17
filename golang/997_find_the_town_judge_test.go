package leetcode

import "testing"

func TestFindJudgeExamples(t *testing.T) {
	if got := findJudge(2, [][]int{{1, 2}}); got != 2 {
		t.Fatalf("findJudge() = %d, want 2", got)
	}
	if got := findJudge(3, [][]int{{1, 3}, {2, 3}}); got != 3 {
		t.Fatalf("findJudge() = %d, want 3", got)
	}
	if got := findJudge(3, [][]int{{1, 3}, {2, 3}, {3, 1}}); got != -1 {
		t.Fatalf("findJudge() = %d, want -1", got)
	}
}
