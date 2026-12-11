package leetcode

import "strings"

// LeetCode #884 - Uncommon Words from Two Sentences
//
// A word is uncommon when it occurs once across the two sentences combined.
func uncommonFromSentences(s1 string, s2 string) []string {
	count := map[string]int{}
	for _, word := range strings.Fields(s1 + " " + s2) {
		count[word]++
	}
	var uncommon []string
	for word, times := range count {
		if times == 1 {
			uncommon = append(uncommon, word)
		}
	}
	return uncommon
}
