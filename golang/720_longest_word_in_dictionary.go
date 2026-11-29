package leetcode

import "sort"

// LeetCode #720 - Longest Word in Dictionary
//
// A word counts when its prefix was already built, and the longest one wins, with alphabetical order breaking ties.
func longestWord(words []string) string {
	sort.Strings(words)
	built := map[string]bool{"": true}
	best := ""
	for _, word := range words {
		if !built[word[:len(word)-1]] {
			continue
		}
		built[word] = true
		if len(word) > len(best) {
			best = word
		}
	}
	return best
}
