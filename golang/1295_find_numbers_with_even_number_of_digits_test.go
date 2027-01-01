package leetcode

import "testing"

func TestFindNumbersExamples(t *testing.T) {
	if got := findNumbers([]int{12, 345, 2, 6, 7896}); got != 2 {
		t.Fatalf("findNumbers() = %d, want 2", got)
	}
	if got := findNumbers([]int{555, 901, 482, 1771}); got != 1 {
		t.Fatalf("findNumbers() = %d, want 1", got)
	}
}
