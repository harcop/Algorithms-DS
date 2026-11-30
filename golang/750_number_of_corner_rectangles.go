package leetcode

// LeetCode #750 - Number Of Corner Rectangles
//
// Two rows form one rectangle for every pair of columns where both rows hold a 1.
func countCornerRectangles(grid [][]int) int {
	rows := len(grid)
	if rows == 0 {
		return 0
	}
	cols := len(grid[0])
	total := 0
	for r1 := 0; r1 < rows; r1++ {
		for r2 := r1 + 1; r2 < rows; r2++ {
			shared := 0
			for c := 0; c < cols; c++ {
				if grid[r1][c] == 1 && grid[r2][c] == 1 {
					shared++
				}
			}
			total += shared * (shared - 1) / 2
		}
	}
	return total
}
