package leetcode

import "testing"

func TestRemoveAdjacentDuplicatesExamples(t *testing.T) {
	if got := removeAdjacentDuplicates("abbaca"); got != "ca" {
		t.Fatalf("removeAdjacentDuplicates() = %q, want ca", got)
	}
	if got := removeAdjacentDuplicates("azxxzy"); got != "ay" {
		t.Fatalf("removeAdjacentDuplicates() = %q, want ay", got)
	}
}
