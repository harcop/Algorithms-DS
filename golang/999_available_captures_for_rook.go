package leetcode

// LeetCode #999 - Available Captures for Rook
//
// The rook looks along its row and column and captures the first pawn that is not blocked by a bishop.
func numRookCaptures(board [][]byte) int {
	row, col := 0, 0
	for r := 0; r < len(board); r++ {
		for c := 0; c < len(board[r]); c++ {
			if board[r][c] == 'R' {
				row, col = r, c
			}
		}
	}
	captures := 0
	directions := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for _, direction := range directions {
		r, c := row+direction[0], col+direction[1]
		for r >= 0 && c >= 0 && r < len(board) && c < len(board[r]) {
			if board[r][c] == 'B' {
				break
			}
			if board[r][c] == 'p' {
				captures++
				break
			}
			r += direction[0]
			c += direction[1]
		}
	}
	return captures
}
