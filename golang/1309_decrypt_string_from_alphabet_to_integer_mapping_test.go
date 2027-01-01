package leetcode

import "testing"

func TestFreqAlphabetsExamples(t *testing.T) {
	if got := freqAlphabets("10#11#12"); got != "jkab" {
		t.Fatalf("freqAlphabets() = %q, want jkab", got)
	}
	if got := freqAlphabets("1326#"); got != "acz" {
		t.Fatalf("freqAlphabets() = %q, want acz", got)
	}
}
