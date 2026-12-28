package leetcode

import (
	"sort"
	"strings"
)

// LeetCode #1181 - Before and After Puzzle
//
// Phrases are grouped by their first word, and each phrase joins every other phrase that starts with its last word.
func beforeAndAfterPuzzles(phrases []string) []string {
	byFirst := map[string][]int{}
	for i, phrase := range phrases {
		first, _, _ := strings.Cut(phrase, " ")
		byFirst[first] = append(byFirst[first], i)
	}
	seen := map[string]bool{}
	answer := []string{}
	for i, phrase := range phrases {
		last := phrase[strings.LastIndex(phrase, " ")+1:]
		for _, j := range byFirst[last] {
			if i == j {
				continue
			}
			joined := phrase + phrases[j][len(last):]
			if !seen[joined] {
				seen[joined] = true
				answer = append(answer, joined)
			}
		}
	}
	sort.Strings(answer)
	return answer
}
