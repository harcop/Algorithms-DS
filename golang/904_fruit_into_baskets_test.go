package leetcode

import "testing"

func TestTotalFruitExamples(t *testing.T) {
	if got := totalFruit([]int{1, 2, 1}); got != 3 {
		t.Fatalf("totalFruit() = %d, want 3", got)
	}
	if got := totalFruit([]int{0, 1, 2, 2}); got != 3 {
		t.Fatalf("totalFruit() = %d, want 3", got)
	}
	if got := totalFruit([]int{1, 2, 3, 2, 2}); got != 4 {
		t.Fatalf("totalFruit() = %d, want 4", got)
	}
}
