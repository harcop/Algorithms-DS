package leetcode

import "testing"

func TestMostCommonWordExample(t *testing.T) {
	paragraph := "Bob hit a ball, the hit BALL flew far after it was hit."
	if got := mostCommonWord(paragraph, []string{"hit"}); got != "ball" {
		t.Fatalf("mostCommonWord() = %q, want ball", got)
	}
}
