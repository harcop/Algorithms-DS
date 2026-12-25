package leetcode

import "testing"

func TestTribonacciExamples(t *testing.T) {
	if got := tribonacci(4); got != 4 {
		t.Fatalf("tribonacci() = %d, want 4", got)
	}
	if got := tribonacci(25); got != 1389537 {
		t.Fatalf("tribonacci() = %d, want 1389537", got)
	}
}
