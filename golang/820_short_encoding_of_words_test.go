package leetcode

import "testing"

func TestMinimumLengthEncodingExamples(t *testing.T) {
	if got := minimumLengthEncoding([]string{"time", "me", "bell"}); got != 10 {
		t.Fatalf("minimumLengthEncoding() = %d, want 10", got)
	}
	if got := minimumLengthEncoding([]string{"t"}); got != 2 {
		t.Fatalf("minimumLengthEncoding() = %d, want 2", got)
	}
}
