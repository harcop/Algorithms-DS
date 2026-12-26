package leetcode

// LeetCode #1143 - Longest Common Subsequence
//
// Matching prefix ends add one to the shorter prefixes, and a mismatch keeps the better of dropping one character.
func longestCommonSubsequence(text1 string, text2 string) int {
	rows, cols := len(text1), len(text2)
	best := make([][]int, rows+1)
	for i := range best {
		best[i] = make([]int, cols+1)
	}
	for i := 1; i <= rows; i++ {
		for j := 1; j <= cols; j++ {
			if text1[i-1] == text2[j-1] {
				best[i][j] = best[i-1][j-1] + 1
				continue
			}
			if best[i-1][j] > best[i][j-1] {
				best[i][j] = best[i-1][j]
			} else {
				best[i][j] = best[i][j-1]
			}
		}
	}
	return best[rows][cols]
}
