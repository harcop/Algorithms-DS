package leetcode

import "testing"

func TestUniqueMorseRepresentationsExample(t *testing.T) {
	got := uniqueMorseRepresentations([]string{"gin", "zen", "gig", "msg"})
	if got != 2 {
		t.Fatalf("uniqueMorseRepresentations() = %d, want 2", got)
	}
}
