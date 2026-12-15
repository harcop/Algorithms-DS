package leetcode

import (
	"strings"
	"testing"
)

func TestShortestSuperstringExamples(t *testing.T) {
	check := func(words []string, length int) {
		got := shortestSuperstring(words)
		if len(got) != length || !coversWords(got, words) {
			t.Fatalf("shortestSuperstring(%v) = %q, want a cover of length %d", words, got, length)
		}
	}
	check([]string{"alex", "loves", "leetcode"}, 17)
	check([]string{"catg", "ctaagt", "gcta", "ttca", "atgcatc"}, 16)
}

func coversWords(text string, words []string) bool {
	for _, word := range words {
		if !strings.Contains(text, word) {
			return false
		}
	}
	return true
}
