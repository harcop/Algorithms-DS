package leetcode

// LeetCode #723 - Candy Crush
//
// Every run of three matching candies is cleared, then each column drops onto the cells that remain.
func candyCrush(board [][]int) [][]int {
	rows, cols := len(board), len(board[0])
	for {
		mark := make([][]bool, rows)
		crushed := false
		for r := range mark {
			mark[r] = make([]bool, cols)
		}
		for r := 0; r < rows; r++ {
			for c := 0; c < cols; c++ {
				value := board[r][c]
				if value == 0 {
					continue
				}
				if c+2 < cols && board[r][c+1] == value && board[r][c+2] == value {
					mark[r][c], mark[r][c+1], mark[r][c+2] = true, true, true
					crushed = true
				}
				if r+2 < rows && board[r+1][c] == value && board[r+2][c] == value {
					mark[r][c], mark[r+1][c], mark[r+2][c] = true, true, true
					crushed = true
				}
			}
		}
		if !crushed {
			return board
		}
		for c := 0; c < cols; c++ {
			write := rows - 1
			for r := rows - 1; r >= 0; r-- {
				if mark[r][c] {
					continue
				}
				board[write][c] = board[r][c]
				write--
			}
			for r := write; r >= 0; r-- {
				board[r][c] = 0
			}
		}
	}
}
