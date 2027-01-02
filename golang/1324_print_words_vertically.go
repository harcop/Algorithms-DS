package leetcode

import "strings"

// LeetCode #1324 - Print Words Vertically
//
// Each output row takes one character from every word, using spaces for shorter words and dropping trailing spaces.
func printVertically(s string) []string {
	words := strings.Split(s, " ")
	height := 0
	for _, word := range words {
		height = max(height, len(word))
	}
	answer := make([]string, height)
	for row := 0; row < height; row++ {
		line := make([]byte, len(words))
		for col, word := range words {
			if row < len(word) {
				line[col] = word[row]
				continue
			}
			line[col] = ' '
		}
		answer[row] = strings.TrimRight(string(line), " ")
	}
	return answer
}
