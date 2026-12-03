package leetcode

import "testing"

func TestCountPrimeSetBitsExamples(t *testing.T) {
	if got := countPrimeSetBits(6, 10); got != 4 {
		t.Fatalf("countPrimeSetBits() = %d, want 4", got)
	}
	if got := countPrimeSetBits(10, 15); got != 5 {
		t.Fatalf("countPrimeSetBits() = %d, want 5", got)
	}
}
