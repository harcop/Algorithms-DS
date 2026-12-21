package leetcode

import "testing"

func TestMissingElementExamples(t *testing.T) {
	if got := missingElement([]int{4, 7, 9, 10}, 1); got != 5 {
		t.Fatalf("missingElement() = %d, want 5", got)
	}
	if got := missingElement([]int{4, 7, 9, 10}, 3); got != 8 {
		t.Fatalf("missingElement() = %d, want 8", got)
	}
	if got := missingElement([]int{1, 2, 4}, 3); got != 6 {
		t.Fatalf("missingElement() = %d, want 6", got)
	}
}
