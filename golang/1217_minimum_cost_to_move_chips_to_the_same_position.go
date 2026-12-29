package leetcode

// LeetCode #1217 - Minimum Cost to Move Chips to The Same Position
//
// Moving by two is free, so every chip only pays to change its parity, and the smaller parity group moves.
func minCostToMoveChips(position []int) int {
	odd := 0
	for _, p := range position {
		odd += p % 2
	}
	return min(odd, len(position)-odd)
}
