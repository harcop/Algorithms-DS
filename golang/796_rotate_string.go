package leetcode

import "strings"

// LeetCode #796 - Rotate String
//
// A rotation of s is a slice of s joined to itself.
func rotateString(s string, goal string) bool {
	return len(s) == len(goal) && strings.Contains(s+s, goal)
}
