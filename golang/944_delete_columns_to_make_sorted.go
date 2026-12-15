package leetcode

// LeetCode #944 - Delete Columns to Make Sorted
//
// A column is deleted when any row steps backward in that column.
func minDeletionSize(strs []string) int {
	deleted := 0
	for col := 0; col < len(strs[0]); col++ {
		for row := 1; row < len(strs); row++ {
			if strs[row][col] < strs[row-1][col] {
				deleted++
				break
			}
		}
	}
	return deleted
}
