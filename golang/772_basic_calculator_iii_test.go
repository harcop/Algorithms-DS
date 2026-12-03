package leetcode

import "testing"

func TestCalculateIIIExamples(t *testing.T) {
	if got := calculateIII("2*(5+5*2)/3+(6/2+8)"); got != 21 {
		t.Fatalf("calculateIII() = %d, want 21", got)
	}
	if got := calculateIII("(2+6*3+5-(3*14/7+2)*5)+3"); got != -12 {
		t.Fatalf("calculateIII() = %d, want -12", got)
	}
	if got := calculateIII("6-4/2"); got != 4 {
		t.Fatalf("calculateIII() = %d, want 4", got)
	}
}
