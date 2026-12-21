package leetcode

import "sort"

// LeetCode #1048 - Longest String Chain
//
// Shorter words are scored first, and a word extends the best chain formed by deleting one of its letters.
func longestStrChain(words []string) int {
	sort.Slice(words, func(i, j int) bool {
		return len(words[i]) < len(words[j])
	})
	best := 1
	chain := map[string]int{}
	for _, word := range words {
		length := 1
		for i := 0; i < len(word); i++ {
			previous := word[:i] + word[i+1:]
			length = max(length, chain[previous]+1)
		}
		chain[word] = length
		best = max(best, length)
	}
	return best
}
