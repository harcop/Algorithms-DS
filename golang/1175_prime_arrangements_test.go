package leetcode

import "testing"

func TestNumPrimeArrangementsExamples(t *testing.T) {
	if got := numPrimeArrangements(5); got != 12 {
		t.Fatalf("numPrimeArrangements() = %d, want 12", got)
	}
	if got := numPrimeArrangements(100); got != 682289015 {
		t.Fatalf("numPrimeArrangements() = %d, want 682289015", got)
	}
}
