package leetcode

import "strings"

// LeetCode #1249 - Minimum Remove to Make Valid Parentheses
//
// Unmatched closing marks are dropped as they appear, and leftover opening marks are dropped from the end.
func minRemoveToMakeValid(s string) string {
	keep := make([]bool, len(s))
	stack := []int{}
	for i := 0; i < len(s); i++ {
		keep[i] = true
		if s[i] == '(' {
			stack = append(stack, i)
			continue
		}
		if s[i] != ')' {
			continue
		}
		if len(stack) == 0 {
			keep[i] = false
			continue
		}
		stack = stack[:len(stack)-1]
	}
	for _, index := range stack {
		keep[index] = false
	}
	var result strings.Builder
	for i := 0; i < len(s); i++ {
		if keep[i] {
			result.WriteByte(s[i])
		}
	}
	return result.String()
}
