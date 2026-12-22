package leetcode

import "strings"

// LeetCode #1078 - Occurrences After Bigram
//
// The text is split into words, and every word that follows the given pair is collected in order.
func findOcurrences(text string, first string, second string) []string {
	words := strings.Split(text, " ")
	found := []string{}
	for i := 0; i+2 < len(words); i++ {
		if words[i] == first && words[i+1] == second {
			found = append(found, words[i+2])
		}
	}
	return found
}
