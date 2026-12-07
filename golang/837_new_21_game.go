package leetcode

// LeetCode #837 - New 21 Game
//
// The chance of each total is the average of the draws that can still be made before reaching k.
func new21Game(n int, k int, maxPts int) float64 {
	if k == 0 || n >= k-1+maxPts {
		return 1
	}
	dp := make([]float64, n+1)
	dp[0] = 1
	window := 1.0
	for score := 1; score <= n; score++ {
		dp[score] = window / float64(maxPts)
		if score < k {
			window += dp[score]
		}
		if score-maxPts >= 0 && score-maxPts < k {
			window -= dp[score-maxPts]
		}
	}
	total := 0.0
	for score := k; score <= n; score++ {
		total += dp[score]
	}
	return total
}
