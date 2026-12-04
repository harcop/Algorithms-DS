package leetcode

// LeetCode #794 - Valid Tic-Tac-Toe State
//
// X starts, so the counts differ by at most one, and only the player who moved last can already have won.
func validTicTacToe(board []string) bool {
	x, o := 0, 0
	for _, row := range board {
		for i := 0; i < len(row); i++ {
			switch row[i] {
			case 'X':
				x++
			case 'O':
				o++
			}
		}
	}
	if x != o && x != o+1 {
		return false
	}
	xWin := playerWins(board, 'X')
	oWin := playerWins(board, 'O')
	if xWin && x != o+1 {
		return false
	}
	if oWin && x != o {
		return false
	}
	return !xWin || !oWin
}

func playerWins(board []string, player byte) bool {
	for i := 0; i < 3; i++ {
		if board[i][0] == player && board[i][1] == player && board[i][2] == player {
			return true
		}
		if board[0][i] == player && board[1][i] == player && board[2][i] == player {
			return true
		}
	}
	if board[0][0] == player && board[1][1] == player && board[2][2] == player {
		return true
	}
	return board[0][2] == player && board[1][1] == player && board[2][0] == player
}
