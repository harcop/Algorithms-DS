package leetcode

// LeetCode #960 - Delete Columns to Make Sorted III
//
// The longest chain of columns that never steps backward in any row is kept, and the rest are deleted.
func minDeletionSizeIII(strs []string) int {
	cols := len(strs[0])
	kept := make([]int, cols)
	best := 1
	for end := 0; end < cols; end++ {
		kept[end] = 1
		for start := 0; start < end; start++ {
			if kept[start]+1 > kept[end] && columnsNonDecreasing(strs, start, end) {
				kept[end] = kept[start] + 1
			}
		}
		best = max(best, kept[end])
	}
	return cols - best
}

func columnsNonDecreasing(strs []string, left, right int) bool {
	for _, row := range strs {
		if row[left] > row[right] {
			return false
		}
	}
	return true
}
