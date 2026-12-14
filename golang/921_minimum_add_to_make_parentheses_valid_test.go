package leetcode

import "testing"

func TestMinAddToMakeValidExamples(t *testing.T) {
	if got := minAddToMakeValid("())"); got != 1 {
		t.Fatalf("minAddToMakeValid() = %d, want 1", got)
	}
	if got := minAddToMakeValid("((("); got != 3 {
		t.Fatalf("minAddToMakeValid() = %d, want 3", got)
	}
}
