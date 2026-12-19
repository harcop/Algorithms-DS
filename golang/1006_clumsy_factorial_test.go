package leetcode

import "testing"

func TestClumsyExamples(t *testing.T) {
	if got := clumsy(4); got != 7 {
		t.Fatalf("clumsy() = %d, want 7", got)
	}
	if got := clumsy(10); got != 12 {
		t.Fatalf("clumsy() = %d, want 12", got)
	}
}
