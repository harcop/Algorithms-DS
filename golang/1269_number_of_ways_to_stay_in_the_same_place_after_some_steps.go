package leetcode

// LeetCode #1269 - Number of Ways to Stay in the Same Place After Some Steps
//
// After each step the ways to stand on every reachable index are the sums of staying, moving left, and moving right.
func numWaysStay(steps int, arrLen int) int {
	const mod = 1_000_000_007
	limit := min(arrLen, steps/2+1)
	dp := make([]int, limit)
	dp[0] = 1
	for step := 0; step < steps; step++ {
		next := make([]int, limit)
		for pos := 0; pos < limit; pos++ {
			next[pos] = dp[pos]
			if pos > 0 {
				next[pos] = (next[pos] + dp[pos-1]) % mod
			}
			if pos+1 < limit {
				next[pos] = (next[pos] + dp[pos+1]) % mod
			}
		}
		dp = next
	}
	return dp[0]
}
