package leetcode

// LeetCode #916 - Word Subsets
//
// One word covers the whole second list when it meets the strongest count of every letter.
func wordSubsets(words1 []string, words2 []string) []string {
	need := [26]int{}
	for _, word := range words2 {
		freq := wordLetterCounts(word)
		for letter := 0; letter < 26; letter++ {
			need[letter] = max(need[letter], freq[letter])
		}
	}
	var universal []string
	for _, word := range words1 {
		freq := wordLetterCounts(word)
		ok := true
		for letter := 0; letter < 26; letter++ {
			if freq[letter] < need[letter] {
				ok = false
				break
			}
		}
		if ok {
			universal = append(universal, word)
		}
	}
	return universal
}

func wordLetterCounts(word string) [26]int {
	var freq [26]int
	for i := 0; i < len(word); i++ {
		freq[word[i]-'a']++
	}
	return freq
}
