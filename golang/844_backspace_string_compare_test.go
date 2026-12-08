package leetcode

import "testing"

func TestBackspaceCompareExamples(t *testing.T) {
	if !backspaceCompare("ab#c", "ad#c") {
		t.Fatalf("backspaceCompare() = false, want true")
	}
	if !backspaceCompare("ab##", "c#d#") {
		t.Fatalf("backspaceCompare() = false, want true")
	}
	if backspaceCompare("a#c", "b") {
		t.Fatalf("backspaceCompare() = true, want false")
	}
}
