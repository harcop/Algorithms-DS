package leetcode

import "sort"

// LeetCode #1051 - Height Checker
//
// The expected line is the sorted heights, and every student standing out of that order must move.
func heightChecker(heights []int) int {
	expected := append([]int(nil), heights...)
	sort.Ints(expected)
	moves := 0
	for i := range heights {
		if heights[i] != expected[i] {
			moves++
		}
	}
	return moves
}
