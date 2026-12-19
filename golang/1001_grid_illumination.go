package leetcode

// LeetCode #1001 - Grid Illumination
//
// A lamp lights its row, column, and both diagonals, and a query then turns off every lamp in the surrounding nine cells.
func gridIllumination(n int, lamps [][]int, queries [][]int) []int {
	rows := map[int]int{}
	cols := map[int]int{}
	diag := map[int]int{}
	anti := map[int]int{}
	lit := map[[2]int]bool{}
	for _, lamp := range lamps {
		row, col := lamp[0], lamp[1]
		cell := [2]int{row, col}
		if lit[cell] {
			continue
		}
		lit[cell] = true
		rows[row]++
		cols[col]++
		diag[row-col]++
		anti[row+col]++
	}
	answer := make([]int, len(queries))
	for i, query := range queries {
		row, col := query[0], query[1]
		if rows[row] > 0 || cols[col] > 0 || diag[row-col] > 0 || anti[row+col] > 0 {
			answer[i] = 1
		}
		for dr := -1; dr <= 1; dr++ {
			for dc := -1; dc <= 1; dc++ {
				nextRow, nextCol := row+dr, col+dc
				cell := [2]int{nextRow, nextCol}
				if !lit[cell] {
					continue
				}
				delete(lit, cell)
				rows[nextRow]--
				cols[nextCol]--
				diag[nextRow-nextCol]--
				anti[nextRow+nextCol]--
			}
		}
	}
	return answer
}
