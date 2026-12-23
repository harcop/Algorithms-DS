package leetcode

import "testing"

func TestNumKLenSubstrNoRepeatsExamples(t *testing.T) {
	if got := numKLenSubstrNoRepeats("havefunonleetcode", 5); got != 6 {
		t.Fatalf("numKLenSubstrNoRepeats() = %d, want 6", got)
	}
	if got := numKLenSubstrNoRepeats("home", 5); got != 0 {
		t.Fatalf("numKLenSubstrNoRepeats() = %d, want 0", got)
	}
}
