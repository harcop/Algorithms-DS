package leetcode

// LeetCode #799 - Champagne Tower
//
// Each glass keeps one cup and splits whatever is left between the two glasses below it.
func champagneTower(poured int, queryRow int, queryGlass int) float64 {
	row := make([]float64, queryRow+1)
	row[0] = float64(poured)
	for r := 0; r < queryRow; r++ {
		next := make([]float64, r+2)
		for glass := 0; glass <= r; glass++ {
			overflow := (row[glass] - 1) / 2
			if overflow <= 0 {
				continue
			}
			next[glass] += overflow
			next[glass+1] += overflow
		}
		row = next
	}
	if row[queryGlass] > 1 {
		return 1
	}
	return row[queryGlass]
}
