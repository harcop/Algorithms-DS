package leetcode

import "testing"

func TestMaxNumberOfBalloonsExamples(t *testing.T) {
	for text, want := range map[string]int{"nlaebolko": 1, "loonbalxballpoon": 2, "leetcode": 0} {
		if got := maxNumberOfBalloons(text); got != want {
			t.Fatalf("maxNumberOfBalloons(%q) = %d, want %d", text, got, want)
		}
	}
}
