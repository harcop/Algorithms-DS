package leetcode

import "testing"

func TestRotateStringExamples(t *testing.T) {
	if !rotateString("abcde", "cdeab") {
		t.Fatalf("rotateString() = false, want true")
	}
	if rotateString("abcde", "abced") {
		t.Fatalf("rotateString() = true, want false")
	}
}
