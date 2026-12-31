package leetcode

// LeetCode #1275 - Find Winner on a Tic Tac Toe Game
//
// Moves are played in order, and the first three-in-a-row, a full board, or leftover moves decide the result.
func tictactoe(moves [][]int) string {
	board := [3][3]byte{}
	won := func(mark byte) bool {
		for i := 0; i < 3; i++ {
			if board[i][0] == mark && board[i][1] == mark && board[i][2] == mark {
				return true
			}
			if board[0][i] == mark && board[1][i] == mark && board[2][i] == mark {
				return true
			}
		}
		return (board[0][0] == mark && board[1][1] == mark && board[2][2] == mark) ||
			(board[0][2] == mark && board[1][1] == mark && board[2][0] == mark)
	}
	for i, move := range moves {
		mark := byte('A')
		if i%2 == 1 {
			mark = 'B'
		}
		board[move[0]][move[1]] = mark
		if won(mark) {
			return string(mark)
		}
	}
	if len(moves) == 9 {
		return "Draw"
	}
	return "Pending"
}
