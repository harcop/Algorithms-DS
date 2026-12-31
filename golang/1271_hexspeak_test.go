package leetcode

import "testing"

func TestToHexspeakExamples(t *testing.T) {
	if got := toHexspeak("257"); got != "IOI" {
		t.Fatalf("toHexspeak(257) = %q, want IOI", got)
	}
	if got := toHexspeak("3"); got != "ERROR" {
		t.Fatalf("toHexspeak(3) = %q, want ERROR", got)
	}
}
