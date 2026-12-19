package leetcode

// LeetCode #1014 - Best Sightseeing Pair
//
// The best earlier value plus its index is kept, and each later spot adds its value minus its index.
func maxScoreSightseeingPair(values []int) int {
	bestLeft := values[0]
	best := 0
	for j := 1; j < len(values); j++ {
		best = max(best, bestLeft+values[j]-j)
		bestLeft = max(bestLeft, values[j]+j)
	}
	return best
}
