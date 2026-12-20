package leetcode

import "testing"

func TestIsBoomerangExamples(t *testing.T) {
	if !isBoomerang([][]int{{1, 1}, {2, 3}, {3, 2}}) {
		t.Fatal("isBoomerang() = false, want true")
	}
	if isBoomerang([][]int{{1, 1}, {2, 2}, {3, 3}}) {
		t.Fatal("isBoomerang() = true, want false")
	}
}
