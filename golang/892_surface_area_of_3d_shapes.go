package leetcode

// LeetCode #892 - Surface Area of 3D Shapes
//
// Every cube starts with six faces, then each stacked or neighboring pair removes the two faces they share.
func surfaceArea(grid [][]int) int {
	area := 0
	for row := range grid {
		for col, height := range grid[row] {
			if height == 0 {
				continue
			}
			area += 4*height + 2
			if row > 0 {
				area -= 2 * min(height, grid[row-1][col])
			}
			if col > 0 {
				area -= 2 * min(height, grid[row][col-1])
			}
		}
	}
	return area
}
