package leetcode

import "sort"

// LeetCode #1033 - Moving Stones Until Consecutive
//
// The longest game closes one gap per move, and the shortest game is over, one jump, or two jumps from the gaps beside the middle stone.
func numMovesStones(a int, b int, c int) []int {
	stones := []int{a, b, c}
	sort.Ints(stones)
	low, mid, high := stones[0], stones[1], stones[2]
	if high-low == 2 {
		return []int{0, 0}
	}
	minimum := 2
	if mid-low <= 2 || high-mid <= 2 {
		minimum = 1
	}
	return []int{minimum, high - low - 2}
}
