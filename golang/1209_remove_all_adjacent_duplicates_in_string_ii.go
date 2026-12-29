package leetcode

import "strings"

// LeetCode #1209 - Remove All Adjacent Duplicates in String II
//
// A stack keeps each run of equal letters with its length, and a run that reaches k is dropped.
func removeAdjacentDuplicatesK(s string, k int) string {
	type run struct {
		letter byte
		count  int
	}
	stack := []run{}
	for i := 0; i < len(s); i++ {
		if len(stack) > 0 && stack[len(stack)-1].letter == s[i] {
			stack[len(stack)-1].count++
		} else {
			stack = append(stack, run{s[i], 1})
		}
		if stack[len(stack)-1].count == k {
			stack = stack[:len(stack)-1]
		}
	}
	var result strings.Builder
	for _, r := range stack {
		result.WriteString(strings.Repeat(string(r.letter), r.count))
	}
	return result.String()
}
