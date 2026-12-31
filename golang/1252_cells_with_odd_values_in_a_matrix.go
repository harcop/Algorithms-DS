package leetcode

// LeetCode #1252 - Cells with Odd Values in a Matrix
//
// Each index only records how often its row and column were chosen, and a cell is odd when those two counts differ in parity.
func oddCells(m int, n int, indices [][]int) int {
	rows := make([]int, m)
	cols := make([]int, n)
	for _, index := range indices {
		rows[index[0]]++
		cols[index[1]]++
	}
	odd := 0
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			if (rows[i]+cols[j])%2 == 1 {
				odd++
			}
		}
	}
	return odd
}
