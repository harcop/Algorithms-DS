package leetcode

import "testing"

func TestHasGroupsSizeXExamples(t *testing.T) {
	if !hasGroupsSizeX([]int{1, 2, 3, 4, 4, 3, 2, 1}) {
		t.Fatal("hasGroupsSizeX() = false, want true")
	}
	if hasGroupsSizeX([]int{1, 1, 1, 2, 2, 2, 3, 3}) {
		t.Fatal("hasGroupsSizeX() = true, want false")
	}
}
