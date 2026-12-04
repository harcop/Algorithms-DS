package leetcode

// LeetCode #792 - Number of Matching Subsequences
//
// A word matches when its letters can be taken from the string in order.
func numMatchingSubseq(s string, words []string) int {
	total := 0
	for _, word := range words {
		if wordIsSubseq(s, word) {
			total++
		}
	}
	return total
}

func wordIsSubseq(s, word string) bool {
	j := 0
	for i := 0; i < len(s) && j < len(word); i++ {
		if s[i] == word[j] {
			j++
		}
	}
	return j == len(word)
}
