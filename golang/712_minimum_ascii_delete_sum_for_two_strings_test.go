package leetcode

import "testing"

func TestMinimumDeleteSumExamples(t *testing.T) {
	if got := minimumDeleteSum("sea", "eat"); got != 231 {
		t.Fatalf("minimumDeleteSum(sea, eat) = %d, want 231", got)
	}
	if got := minimumDeleteSum("delete", "leet"); got != 403 {
		t.Fatalf("minimumDeleteSum(delete, leet) = %d, want 403", got)
	}
}
