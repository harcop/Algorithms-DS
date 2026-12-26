package leetcode

import "testing"

func TestCanConvertExamples(t *testing.T) {
	if !canConvert("aabcc", "ccdee") {
		t.Fatal("canConvert() = false, want true")
	}
	if canConvert("leetcode", "codeleet") {
		t.Fatal("canConvert() = true, want false")
	}
}
