package leetcode

// LeetCode #890 - Find and Replace Pattern
//
// A word matches when its letters and the pattern letters rename each other in both directions.
func findAndReplacePattern(words []string, pattern string) []string {
	var matched []string
	for _, word := range words {
		if patternMatches(word, pattern) {
			matched = append(matched, word)
		}
	}
	return matched
}

func patternMatches(word, pattern string) bool {
	if len(word) != len(pattern) {
		return false
	}
	toWord := map[byte]byte{}
	toPattern := map[byte]byte{}
	for i := range word {
		letter, token := word[i], pattern[i]
		if mapped, ok := toWord[token]; ok && mapped != letter {
			return false
		}
		if mapped, ok := toPattern[letter]; ok && mapped != token {
			return false
		}
		toWord[token] = letter
		toPattern[letter] = token
	}
	return true
}
