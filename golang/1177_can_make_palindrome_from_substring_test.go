package leetcode

import "testing"

func TestCanMakePaliQueriesExamples(t *testing.T) {
	got := canMakePaliQueries("abcda", [][]int{{3, 3, 0}, {1, 2, 0}, {0, 3, 1}, {0, 3, 2}, {0, 4, 1}})
	if !sameBools(got, []bool{true, false, false, true, true}) {
		t.Fatalf("canMakePaliQueries() = %v, want [true false false true true]", got)
	}
	got = canMakePaliQueries("lyb", [][]int{{0, 1, 0}, {2, 2, 1}})
	if !sameBools(got, []bool{false, true}) {
		t.Fatalf("canMakePaliQueries() = %v, want [false true]", got)
	}
}
