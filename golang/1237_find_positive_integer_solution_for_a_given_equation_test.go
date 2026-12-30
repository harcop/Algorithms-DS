package leetcode

import "testing"

func TestFindSolutionExamples(t *testing.T) {
	got := findSolution(func(x, y int) int { return x + y }, 5)
	if !samePoints(got, [][]int{{1, 4}, {2, 3}, {3, 2}, {4, 1}}) {
		t.Fatalf("findSolution(x+y, 5) = %v", got)
	}
	got = findSolution(func(x, y int) int { return x * y }, 5)
	if !samePoints(got, [][]int{{1, 5}, {5, 1}}) {
		t.Fatalf("findSolution(x*y, 5) = %v", got)
	}
}
