package leetcode

// LeetCode #1198 - Find Smallest Common Element in All Rows
//
// Each value is counted across rows, and the first value in the first row that appears in every row is returned.
func smallestCommonElement(mat [][]int) int {
	count := map[int]int{}
	for _, row := range mat {
		for _, value := range row {
			count[value]++
		}
	}
	for _, value := range mat[0] {
		if count[value] == len(mat) {
			return value
		}
	}
	return -1
}
