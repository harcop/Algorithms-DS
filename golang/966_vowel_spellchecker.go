package leetcode

import "strings"

// LeetCode #966 - Vowel Spellchecker
//
// A query keeps an exact word, otherwise the first capitalization match, otherwise the first vowel-pattern match.
func spellchecker(wordlist []string, queries []string) []string {
	exact := map[string]struct{}{}
	lowered := map[string]string{}
	vowels := map[string]string{}
	for _, word := range wordlist {
		exact[word] = struct{}{}
		key := strings.ToLower(word)
		if _, ok := lowered[key]; !ok {
			lowered[key] = word
		}
		mask := vowelPattern(key)
		if _, ok := vowels[mask]; !ok {
			vowels[mask] = word
		}
	}
	answer := make([]string, len(queries))
	for i, query := range queries {
		if _, ok := exact[query]; ok {
			answer[i] = query
			continue
		}
		key := strings.ToLower(query)
		if word, ok := lowered[key]; ok {
			answer[i] = word
			continue
		}
		if word, ok := vowels[vowelPattern(key)]; ok {
			answer[i] = word
		}
	}
	return answer
}

func vowelPattern(word string) string {
	letters := []byte(word)
	for i, letter := range letters {
		switch letter {
		case 'a', 'e', 'i', 'o', 'u':
			letters[i] = '*'
		}
	}
	return string(letters)
}
