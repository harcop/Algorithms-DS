package leetcode

// LeetCode #1301 - Number of Paths with Max Score
//
// Each cell takes the best score that can arrive from below, the right, or the diagonal, and equal scores add their path counts.
func pathsWithMaxScore(board []string) []int {
	const mod = 1_000_000_007
	n := len(board)
	score := make([][]int, n)
	ways := make([][]int, n)
	for i := 0; i < n; i++ {
		score[i] = make([]int, n)
		ways[i] = make([]int, n)
		for j := 0; j < n; j++ {
			score[i][j] = -1
		}
	}
	score[n-1][n-1] = 0
	ways[n-1][n-1] = 1
	dirs := [3][2]int{{1, 0}, {0, 1}, {1, 1}}
	for row := n - 1; row >= 0; row-- {
		for col := n - 1; col >= 0; col-- {
			if board[row][col] == 'X' || (row == n-1 && col == n-1) {
				continue
			}
			best, count := -1, 0
			for _, step := range dirs {
				prevRow, prevCol := row+step[0], col+step[1]
				if prevRow >= n || prevCol >= n || score[prevRow][prevCol] < 0 {
					continue
				}
				if score[prevRow][prevCol] > best {
					best = score[prevRow][prevCol]
					count = ways[prevRow][prevCol]
					continue
				}
				if score[prevRow][prevCol] == best {
					count = (count + ways[prevRow][prevCol]) % mod
				}
			}
			if best < 0 {
				continue
			}
			if board[row][col] != 'E' {
				best += int(board[row][col] - '0')
			}
			score[row][col] = best
			ways[row][col] = count
		}
	}
	if ways[0][0] == 0 {
		return []int{0, 0}
	}
	return []int{score[0][0], ways[0][0]}
}
