package leetcode

import "testing"

func TestSequentialDigitsExamples(t *testing.T) {
	if got := sequentialDigits(100, 300); !sameInts(got, []int{123, 234}) {
		t.Fatalf("sequentialDigits() = %v, want [123 234]", got)
	}
	if got := sequentialDigits(1000, 13000); !sameInts(got, []int{1234, 2345, 3456, 4567, 5678, 6789, 12345}) {
		t.Fatalf("sequentialDigits() = %v, want [1234 2345 3456 4567 5678 6789 12345]", got)
	}
}
