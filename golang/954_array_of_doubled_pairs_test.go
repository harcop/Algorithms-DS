package leetcode

import "testing"

func TestCanReorderDoubledExamples(t *testing.T) {
	if canReorderDoubled([]int{3, 1, 3, 6}) {
		t.Fatal("canReorderDoubled() = true, want false")
	}
	if canReorderDoubled([]int{2, 1, 2, 6}) {
		t.Fatal("canReorderDoubled() = true, want false")
	}
	if !canReorderDoubled([]int{4, -2, 2, -4}) {
		t.Fatal("canReorderDoubled() = false, want true")
	}
}
