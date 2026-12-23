package leetcode

import "testing"

func TestHighFiveExamples(t *testing.T) {
	got := highFive([][]int{{1, 91}, {1, 92}, {2, 93}, {2, 97}, {1, 60}, {2, 77}, {1, 65}, {1, 87}, {1, 100}, {2, 100}, {2, 76}})
	want := [][]int{{1, 87}, {2, 88}}
	if !sameRows(got, want) {
		t.Fatalf("highFive() = %v, want %v", got, want)
	}
	got = highFive([][]int{{1, 100}, {7, 100}, {1, 100}, {7, 100}, {1, 100}, {7, 100}, {1, 100}, {7, 100}, {1, 100}, {7, 100}})
	want = [][]int{{1, 100}, {7, 100}}
	if !sameRows(got, want) {
		t.Fatalf("highFive() = %v, want %v", got, want)
	}
}
