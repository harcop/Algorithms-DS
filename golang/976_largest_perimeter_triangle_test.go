package leetcode

import "testing"

func TestLargestPerimeterExamples(t *testing.T) {
	if got := largestPerimeter([]int{2, 1, 2}); got != 5 {
		t.Fatalf("largestPerimeter() = %d, want 5", got)
	}
	if got := largestPerimeter([]int{1, 2, 1}); got != 0 {
		t.Fatalf("largestPerimeter() = %d, want 0", got)
	}
}
