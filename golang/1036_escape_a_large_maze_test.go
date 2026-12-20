package leetcode

import "testing"

func TestIsEscapePossibleExamples(t *testing.T) {
	if isEscapePossible([][]int{{0, 1}, {1, 0}}, []int{0, 0}, []int{0, 2}) {
		t.Fatal("isEscapePossible() = true, want false")
	}
	if !isEscapePossible(nil, []int{0, 0}, []int{999999, 999999}) {
		t.Fatal("isEscapePossible() = false, want true")
	}
}
