package leetcode

// LeetCode #955 - Delete Columns to Make Sorted II
//
// A column is kept when it does not reverse any still-tied row pair, and a strict step closes that pair.
func minDeletionSizeII(strs []string) int {
	rows, cols := len(strs), len(strs[0])
	settled := make([]bool, rows-1)
	deleted := 0
	for col := 0; col < cols; col++ {
		cuts := false
		for row := 0; row < rows-1; row++ {
			if !settled[row] && strs[row][col] > strs[row+1][col] {
				cuts = true
				break
			}
		}
		if cuts {
			deleted++
			continue
		}
		for row := 0; row < rows-1; row++ {
			if strs[row][col] < strs[row+1][col] {
				settled[row] = true
			}
		}
	}
	return deleted
}
