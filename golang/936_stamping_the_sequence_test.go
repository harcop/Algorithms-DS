package leetcode

import "testing"

func TestMovesToStampExamples(t *testing.T) {
	check := func(stamp, target string) {
		moves := movesToStamp(stamp, target)
		if stampedText(stamp, target, moves) != target {
			t.Fatalf("movesToStamp(%q, %q) = %v, which does not form the target", stamp, target, moves)
		}
	}
	check("abc", "ababc")
	check("abca", "aabcaca")
}

func stampedText(stamp, target string, moves []int) string {
	if len(moves) > 10*len(target) {
		return ""
	}
	text := make([]byte, len(target))
	for i := range text {
		text[i] = '?'
	}
	for _, start := range moves {
		if start < 0 || start+len(stamp) > len(target) {
			return ""
		}
		copy(text[start:start+len(stamp)], stamp)
	}
	return string(text)
}
