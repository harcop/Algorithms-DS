package leetcode

// LeetCode #1176 - Diet Plan Performance
//
// Each window of k days adds a point above the upper bound and removes a point below the lower bound.
func dietPlanPerformance(calories []int, k int, lower int, upper int) int {
	window, points := 0, 0
	for i, value := range calories {
		window += value
		if i >= k {
			window -= calories[i-k]
		}
		if i+1 < k {
			continue
		}
		if window < lower {
			points--
			continue
		}
		if window > upper {
			points++
		}
	}
	return points
}
