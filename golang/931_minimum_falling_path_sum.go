package leetcode

// LeetCode #931 - Minimum Falling Path Sum
//
// Each cell extends the cheapest path that arrived from the three cells above it.
func minFallingPathSum(matrix [][]int) int {
	n := len(matrix)
	path := append([]int(nil), matrix[0]...)
	for row := 1; row < n; row++ {
		next := make([]int, n)
		for col := 0; col < n; col++ {
			best := path[col]
			if col > 0 {
				best = min(best, path[col-1])
			}
			if col+1 < n {
				best = min(best, path[col+1])
			}
			next[col] = matrix[row][col] + best
		}
		path = next
	}
	best := path[0]
	for _, value := range path[1:] {
		best = min(best, value)
	}
	return best
}
