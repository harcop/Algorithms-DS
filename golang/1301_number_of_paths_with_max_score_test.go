package leetcode

import "testing"

func TestPathsWithMaxScoreExamples(t *testing.T) {
	if got := pathsWithMaxScore([]string{"E23", "2X2", "12S"}); !sameInts(got, []int{7, 1}) {
		t.Fatalf("pathsWithMaxScore() = %v, want [7 1]", got)
	}
	if got := pathsWithMaxScore([]string{"E12", "1X1", "21S"}); !sameInts(got, []int{4, 2}) {
		t.Fatalf("pathsWithMaxScore() = %v, want [4 2]", got)
	}
	if got := pathsWithMaxScore([]string{"E11", "XXX", "11S"}); !sameInts(got, []int{0, 0}) {
		t.Fatalf("pathsWithMaxScore() = %v, want [0 0]", got)
	}
}
