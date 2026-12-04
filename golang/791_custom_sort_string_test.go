package leetcode

import "testing"

func TestCustomSortStringExamples(t *testing.T) {
	if got := customSortString("cba", "abcd"); got != "cbad" {
		t.Fatalf("customSortString() = %q, want cbad", got)
	}
	if got := customSortString("bcafg", "abcd"); got != "bcad" {
		t.Fatalf("customSortString() = %q, want bcad", got)
	}
}
