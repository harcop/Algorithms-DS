package leetcode

// LeetCode #809 - Expressive Words
//
// A group can be stretched only when the target group is at least three and no shorter than the word's group.
func expressiveWords(s string, words []string) int {
	total := 0
	for _, word := range words {
		if canStretch(s, word) {
			total++
		}
	}
	return total
}

func canStretch(s, word string) bool {
	i, j := 0, 0
	for i < len(s) && j < len(word) {
		if s[i] != word[j] {
			return false
		}
		si, sj := i, j
		for i < len(s) && s[i] == s[si] {
			i++
		}
		for j < len(word) && word[j] == word[sj] {
			j++
		}
		source, target := i-si, j-sj
		if source < target || (source != target && source < 3) {
			return false
		}
	}
	return i == len(s) && j == len(word)
}
