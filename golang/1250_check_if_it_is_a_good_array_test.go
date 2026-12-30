package leetcode

import "testing"

func TestIsGoodArrayExamples(t *testing.T) {
	if !isGoodArray([]int{12, 5, 7, 23}) {
		t.Fatal("isGoodArray() = false, want true")
	}
	if !isGoodArray([]int{29, 6, 10}) {
		t.Fatal("isGoodArray() = false, want true")
	}
	if isGoodArray([]int{3, 6}) {
		t.Fatal("isGoodArray() = true, want false")
	}
}
