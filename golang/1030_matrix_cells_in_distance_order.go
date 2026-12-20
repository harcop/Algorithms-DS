package leetcode

import "sort"

// LeetCode #1030 - Matrix Cells in Distance Order
//
// Every cell is listed and then ordered by its Manhattan distance from the center.
func allCellsDistOrder(rows int, cols int, rCenter int, cCenter int) [][]int {
	cells := make([][]int, 0, rows*cols)
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			cells = append(cells, []int{row, col})
		}
	}
	sort.Slice(cells, func(i, j int) bool {
		left := absInt(cells[i][0]-rCenter) + absInt(cells[i][1]-cCenter)
		right := absInt(cells[j][0]-rCenter) + absInt(cells[j][1]-cCenter)
		return left < right
	})
	return cells
}
