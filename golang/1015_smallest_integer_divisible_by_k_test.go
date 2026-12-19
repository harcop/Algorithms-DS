package leetcode

import "testing"

func TestSmallestRepunitDivByKExamples(t *testing.T) {
	if got := smallestRepunitDivByK(1); got != 1 {
		t.Fatalf("smallestRepunitDivByK() = %d, want 1", got)
	}
	if got := smallestRepunitDivByK(2); got != -1 {
		t.Fatalf("smallestRepunitDivByK() = %d, want -1", got)
	}
	if got := smallestRepunitDivByK(3); got != 3 {
		t.Fatalf("smallestRepunitDivByK() = %d, want 3", got)
	}
}
