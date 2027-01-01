package leetcode

// LeetCode #1292 - Maximum Side Length of a Square with Sum Less than or Equal to Threshold
//
// Prefix sums give every square total, and the largest side whose cheapest square stays within the threshold is kept.
func maxSideLength(mat [][]int, threshold int) int {
	rows, cols := len(mat), len(mat[0])
	prefix := make([][]int, rows+1)
	for i := range prefix {
		prefix[i] = make([]int, cols+1)
	}
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			prefix[row+1][col+1] = mat[row][col] + prefix[row][col+1] + prefix[row+1][col] - prefix[row][col]
		}
	}
	squareSum := func(row, col, side int) int {
		return prefix[row+side][col+side] - prefix[row][col+side] - prefix[row+side][col] + prefix[row][col]
	}
	limit := rows
	if cols < limit {
		limit = cols
	}
	best, low, high := 0, 1, limit
	for low <= high {
		side := (low + high) / 2
		found := false
		for row := 0; row+side <= rows && !found; row++ {
			for col := 0; col+side <= cols; col++ {
				if squareSum(row, col, side) <= threshold {
					found = true
					break
				}
			}
		}
		if found {
			best = side
			low = side + 1
			continue
		}
		high = side - 1
	}
	return best
}
