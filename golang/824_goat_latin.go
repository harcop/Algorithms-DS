package leetcode

import "strings"

// LeetCode #824 - Goat Latin
//
// A consonant's first letter moves to the end, then every word gains "ma" and one more "a" than the word before it.
func toGoatLatin(sentence string) string {
	words := strings.Fields(sentence)
	var b strings.Builder
	for i, word := range words {
		if i > 0 {
			b.WriteByte(' ')
		}
		if goatVowel(word[0]) {
			b.WriteString(word)
		} else {
			b.WriteString(word[1:])
			b.WriteByte(word[0])
		}
		b.WriteString("ma")
		for extra := 0; extra <= i; extra++ {
			b.WriteByte('a')
		}
	}
	return b.String()
}

func goatVowel(c byte) bool {
	switch c {
	case 'a', 'e', 'i', 'o', 'u', 'A', 'E', 'I', 'O', 'U':
		return true
	default:
		return false
	}
}
