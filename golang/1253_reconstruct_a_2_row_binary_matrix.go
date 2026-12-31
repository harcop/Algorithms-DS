package leetcode

// LeetCode #1253 - Reconstruct a 2-Row Binary Matrix
//
// Columns that need two ones are filled first, and each remaining one goes to the row that still has room.
func reconstructMatrix(upper int, lower int, colsum []int) [][]int {
	n := len(colsum)
	matrix := [][]int{make([]int, n), make([]int, n)}
	for i, sum := range colsum {
		if sum != 2 {
			continue
		}
		matrix[0][i], matrix[1][i] = 1, 1
		upper--
		lower--
	}
	if upper < 0 || lower < 0 {
		return [][]int{}
	}
	for i, sum := range colsum {
		if sum != 1 {
			continue
		}
		if upper > 0 {
			matrix[0][i] = 1
			upper--
			continue
		}
		if lower > 0 {
			matrix[1][i] = 1
			lower--
			continue
		}
		return [][]int{}
	}
	if upper != 0 || lower != 0 {
		return [][]int{}
	}
	return matrix
}
