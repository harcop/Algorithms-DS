package leetcode

import "testing"

func TestBuddyStringsExamples(t *testing.T) {
	if !buddyStrings("ab", "ba") {
		t.Fatalf("buddyStrings() = false, want true")
	}
	if buddyStrings("ab", "ab") {
		t.Fatalf("buddyStrings() = true, want false")
	}
	if !buddyStrings("aa", "aa") {
		t.Fatalf("buddyStrings() = false, want true")
	}
	if !buddyStrings("aaaaaaabc", "aaaaaaacb") {
		t.Fatalf("buddyStrings() = false, want true")
	}
}
