package leetcode

import "sort"

// LeetCode #1102 - Path With Maximum Minimum Value
//
// Cells are opened from largest to smallest, and the first value that connects the two corners is the best path score.
func maximumMinimumPath(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	type cell struct {
		value int
		row   int
		col   int
	}
	cells := make([]cell, 0, rows*cols)
	parent := make([]int, rows*cols)
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			cells = append(cells, cell{grid[row][col], row, col})
			parent[row*cols+col] = row*cols + col
		}
	}
	sort.Slice(cells, func(i, j int) bool {
		return cells[i].value > cells[j].value
	})
	var find func(int) int
	find = func(index int) int {
		if parent[index] != index {
			parent[index] = find(parent[index])
		}
		return parent[index]
	}
	seen := make([][]bool, rows)
	for row := range seen {
		seen[row] = make([]bool, cols)
	}
	dirs := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	answer := 0
	for _, current := range cells {
		answer = current.value
		seen[current.row][current.col] = true
		for _, dir := range dirs {
			row, col := current.row+dir[0], current.col+dir[1]
			if row < 0 || col < 0 || row >= rows || col >= cols || !seen[row][col] {
				continue
			}
			parent[find(row*cols+col)] = find(current.row*cols + current.col)
		}
		if find(0) == find(rows*cols-1) {
			return answer
		}
	}
	return answer
}
