package leetcode

import "testing"

func TestNumSimilarGroupsExamples(t *testing.T) {
	if got := numSimilarGroups([]string{"tars", "rats", "arts", "star"}); got != 2 {
		t.Fatalf("numSimilarGroups() = %d, want 2", got)
	}
	if got := numSimilarGroups([]string{"omv", "ovm"}); got != 1 {
		t.Fatalf("numSimilarGroups() = %d, want 1", got)
	}
}
