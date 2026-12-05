package leetcode

// LeetCode #807 - Max Increase to Keep City Skyline
//
// A building can grow to the lower of its row's tallest building and its column's tallest building.
func maxIncreaseKeepingSkyline(grid [][]int) int {
	n := len(grid)
	rowMax := make([]int, n)
	colMax := make([]int, n)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			rowMax[r] = max(rowMax[r], grid[r][c])
			colMax[c] = max(colMax[c], grid[r][c])
		}
	}
	total := 0
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			total += min(rowMax[r], colMax[c]) - grid[r][c]
		}
	}
	return total
}
