package leetcode

// LeetCode #1034 - Coloring A Border
//
// The connected component is collected first, and a cell is recolored when it touches the edge or a cell outside that component.
func colorBorder(grid [][]int, row int, col int, color int) [][]int {
	rows, cols := len(grid), len(grid[0])
	original := grid[row][col]
	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}
	component := [][2]int{}
	var walk func(int, int)
	walk = func(r int, c int) {
		if r < 0 || c < 0 || r >= rows || c >= cols || visited[r][c] || grid[r][c] != original {
			return
		}
		visited[r][c] = true
		component = append(component, [2]int{r, c})
		walk(r+1, c)
		walk(r-1, c)
		walk(r, c+1)
		walk(r, c-1)
	}
	walk(row, col)
	directions := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for _, cell := range component {
		r, c := cell[0], cell[1]
		border := r == 0 || c == 0 || r == rows-1 || c == cols-1
		for _, direction := range directions {
			nextRow, nextCol := r+direction[0], c+direction[1]
			if nextRow < 0 || nextCol < 0 || nextRow >= rows || nextCol >= cols || !visited[nextRow][nextCol] {
				border = true
				break
			}
		}
		if border {
			grid[r][c] = color
		}
	}
	return grid
}
