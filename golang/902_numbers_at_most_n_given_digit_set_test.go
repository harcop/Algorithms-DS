package leetcode

import "testing"

func TestAtMostNGivenDigitSetExamples(t *testing.T) {
	if got := atMostNGivenDigitSet([]string{"1", "3", "5", "7"}, 100); got != 20 {
		t.Fatalf("atMostNGivenDigitSet() = %d, want 20", got)
	}
	if got := atMostNGivenDigitSet([]string{"1", "4", "9"}, 1000000000); got != 29523 {
		t.Fatalf("atMostNGivenDigitSet() = %d, want 29523", got)
	}
	if got := atMostNGivenDigitSet([]string{"7"}, 8); got != 1 {
		t.Fatalf("atMostNGivenDigitSet() = %d, want 1", got)
	}
	if got := atMostNGivenDigitSet([]string{"1"}, 11); got != 2 {
		t.Fatalf("atMostNGivenDigitSet() = %d, want 2", got)
	}
}
