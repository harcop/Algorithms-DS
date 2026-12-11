package leetcode

// LeetCode #885 - Spiral Matrix III
//
// The walk starts east and lengthens every second turn, keeping only the cells that stay inside the grid.
func spiralMatrixIII(rows int, cols int, rStart int, cStart int) [][]int {
	path := make([][]int, 0, rows*cols)
	dirs := [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	row, col := rStart, cStart
	path = append(path, []int{row, col})
	for leg := 1; len(path) < rows*cols; leg++ {
		for turn := 0; turn < 2 && len(path) < rows*cols; turn++ {
			facing := dirs[((leg-1)*2+turn)%4]
			for step := 0; step < leg && len(path) < rows*cols; step++ {
				row += facing[0]
				col += facing[1]
				if row >= 0 && row < rows && col >= 0 && col < cols {
					path = append(path, []int{row, col})
				}
			}
		}
	}
	return path
}
