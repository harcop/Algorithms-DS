package leetcode

import "testing"

func TestWordFilterExamples(t *testing.T) {
	filter := NewWordFilter([]string{"apple"})
	if got := filter.F("a", "e"); got != 0 {
		t.Fatalf("F(a, e) = %d, want 0", got)
	}
	if got := filter.F("b", "e"); got != -1 {
		t.Fatalf("F(b, e) = %d, want -1", got)
	}

	later := NewWordFilter([]string{"apple", "apple"})
	if got := later.F("a", "e"); got != 1 {
		t.Fatalf("F(a, e) = %d, want 1", got)
	}
}
