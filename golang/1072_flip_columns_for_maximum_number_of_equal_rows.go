package leetcode

// LeetCode #1072 - Flip Columns For Maximum Number of Equal Rows
//
// A row can become uniform exactly when it matches another row or its complement, so each row is normalized and the most common pattern is counted.
func maxEqualRowsAfterFlips(matrix [][]int) int {
	count := map[string]int{}
	best := 0
	for _, row := range matrix {
		pattern := make([]byte, len(row))
		flip := row[0]
		for i, value := range row {
			if value == flip {
				pattern[i] = '0'
				continue
			}
			pattern[i] = '1'
		}
		key := string(pattern)
		count[key]++
		best = max(best, count[key])
	}
	return best
}
