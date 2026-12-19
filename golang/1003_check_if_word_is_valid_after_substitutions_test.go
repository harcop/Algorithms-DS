package leetcode

import "testing"

func TestIsValidAbcExamples(t *testing.T) {
	if !isValidAbc("aabcbc") {
		t.Fatal("isValidAbc() = false, want true")
	}
	if !isValidAbc("abcabcababcc") {
		t.Fatal("isValidAbc() = false, want true")
	}
	if isValidAbc("abccba") {
		t.Fatal("isValidAbc() = true, want false")
	}
}
