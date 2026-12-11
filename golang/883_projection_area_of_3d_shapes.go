package leetcode

// LeetCode #883 - Projection Area of 3D Shapes
//
// The top view counts occupied cells, and the two side views add the tallest stack in each row and column.
func projectionArea(grid [][]int) int {
	area := 0
	for row := range grid {
		rowMax, colMax := 0, 0
		for col := range grid[row] {
			if grid[row][col] > 0 {
				area++
			}
			rowMax = max(rowMax, grid[row][col])
			colMax = max(colMax, grid[col][row])
		}
		area += rowMax + colMax
	}
	return area
}
