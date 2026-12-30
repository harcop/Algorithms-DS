package leetcode

// LeetCode #1222 - Queens That Can Attack the King
//
// From the king, each of the eight directions walks outward and keeps the first queen it meets.
func queensAttacktheKing(queens [][]int, king []int) [][]int {
	board := [8][8]bool{}
	for _, queen := range queens {
		board[queen[0]][queen[1]] = true
	}
	answer := [][]int{}
	for _, step := range [8][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {1, -1}, {-1, 1}, {-1, -1}} {
		row, col := king[0]+step[0], king[1]+step[1]
		for row >= 0 && row < 8 && col >= 0 && col < 8 {
			if board[row][col] {
				answer = append(answer, []int{row, col})
				break
			}
			row += step[0]
			col += step[1]
		}
	}
	return answer
}
