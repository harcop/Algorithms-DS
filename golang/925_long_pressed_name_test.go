package leetcode

import "testing"

func TestIsLongPressedNameExamples(t *testing.T) {
	if !isLongPressedName("alex", "aaleex") {
		t.Fatal("isLongPressedName(alex) = false, want true")
	}
	if isLongPressedName("saeed", "ssaaedd") {
		t.Fatal("isLongPressedName(saeed) = true, want false")
	}
	if !isLongPressedName("leelee", "lleeelee") {
		t.Fatal("isLongPressedName(leelee) = false, want true")
	}
}
