package leetcode

// LeetCode #782 - Transform to Chessboard
//
// Every row is one of two complementary patterns, and each swap fixes one misplaced pair.
func movesToChessboard(board [][]int) int {
	n := len(board)
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if board[0][0]^board[r][0]^board[0][c]^board[r][c] != 0 {
				return -1
			}
		}
	}
	rowSum, colSum, rowSwap, colSwap := 0, 0, 0, 0
	for i := 0; i < n; i++ {
		rowSum += board[0][i]
		colSum += board[i][0]
		if board[i][0] == i%2 {
			rowSwap++
		}
		if board[0][i] == i%2 {
			colSwap++
		}
	}
	if rowSum != n/2 && rowSum != (n+1)/2 {
		return -1
	}
	if colSum != n/2 && colSum != (n+1)/2 {
		return -1
	}
	if n%2 == 1 {
		if rowSwap%2 == 1 {
			rowSwap = n - rowSwap
		}
		if colSwap%2 == 1 {
			colSwap = n - colSwap
		}
	} else {
		rowSwap = min(rowSwap, n-rowSwap)
		colSwap = min(colSwap, n-colSwap)
	}
	return (rowSwap + colSwap) / 2
}
