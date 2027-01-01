package leetcode

// LeetCode #1289 - Minimum Falling Path Sum II
//
// Each row keeps the cheapest and second-cheapest arrivals, and a cell uses the second when it sits in the previous cheapest column.
func minFallingPathSumII(grid [][]int) int {
	prev := append([]int(nil), grid[0]...)
	for row := 1; row < len(grid); row++ {
		first, second, firstCol := 1<<30, 1<<30, -1
		for col, value := range prev {
			if value < first {
				second = first
				first, firstCol = value, col
				continue
			}
			if value < second {
				second = value
			}
		}
		next := make([]int, len(grid))
		for col := range next {
			best := first
			if col == firstCol {
				best = second
			}
			next[col] = grid[row][col] + best
		}
		prev = next
	}
	answer := prev[0]
	for _, value := range prev {
		if value < answer {
			answer = value
		}
	}
	return answer
}
