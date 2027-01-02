package leetcode

import "sort"

// LeetCode #1337 - The K Weakest Rows in a Matrix
//
// Rows are ordered by soldier count, then by index, and the first k indices are returned.
func kWeakestRows(mat [][]int, k int) []int {
	type row struct {
		index    int
		soldiers int
	}
	rows := make([]row, len(mat))
	for i, values := range mat {
		soldiers := 0
		for _, value := range values {
			soldiers += value
		}
		rows[i] = row{index: i, soldiers: soldiers}
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].soldiers != rows[j].soldiers {
			return rows[i].soldiers < rows[j].soldiers
		}
		return rows[i].index < rows[j].index
	})
	answer := make([]int, k)
	for i := 0; i < k; i++ {
		answer[i] = rows[i].index
	}
	return answer
}
