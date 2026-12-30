package leetcode

// LeetCode #1230 - Toss Strange Coins
//
// Each coin updates the chance of every head count by landing heads or tails on the previous totals.
func probabilityOfHeads(prob []float64, target int) float64 {
	dp := make([]float64, target+1)
	dp[0] = 1
	for _, p := range prob {
		for heads := target; heads >= 0; heads-- {
			tails := dp[heads] * (1 - p)
			if heads == 0 {
				dp[heads] = tails
				continue
			}
			dp[heads] = tails + dp[heads-1]*p
		}
	}
	return dp[target]
}
