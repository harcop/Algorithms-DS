package leetcode

import "strings"

// LeetCode #804 - Unique Morse Code Words
//
// Each word is spelled in Morse, and only the distinct spellings are counted.
func uniqueMorseRepresentations(words []string) int {
	seen := map[string]struct{}{}
	for _, word := range words {
		var b strings.Builder
		for i := 0; i < len(word); i++ {
			b.WriteString(morseCode[word[i]-'a'])
		}
		seen[b.String()] = struct{}{}
	}
	return len(seen)
}

var morseCode = []string{
	".-", "-...", "-.-.", "-..", ".", "..-.", "--.", "....", "..", ".---", "-.-", ".-..", "--",
	"-.", "---", ".--.", "--.-", ".-.", "...", "-", "..-", "...-", ".--", "-..-", "-.--", "--..",
}
