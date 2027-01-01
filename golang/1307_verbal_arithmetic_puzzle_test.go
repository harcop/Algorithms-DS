package leetcode

import "testing"

func TestIsSolvableExamples(t *testing.T) {
	if !isSolvable([]string{"SEND", "MORE"}, "MONEY") {
		t.Fatal("isSolvable() = false, want true")
	}
	if !isSolvable([]string{"SIX", "SEVEN", "SEVEN"}, "TWENTY") {
		t.Fatal("isSolvable() = false, want true")
	}
	if isSolvable([]string{"LEET", "CODE"}, "POINT") {
		t.Fatal("isSolvable() = true, want false")
	}
}
