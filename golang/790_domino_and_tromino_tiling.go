package leetcode

// LeetCode #790 - Domino and Tromino Tiling
//
// A board of width n builds on the full coverings one and three steps behind it.
func numTilings(n int) int {
	const mod = 1_000_000_007
	if n == 1 {
		return 1
	}
	dp := make([]int, n+1)
	dp[0], dp[1], dp[2] = 1, 1, 2
	for i := 3; i <= n; i++ {
		dp[i] = (2*dp[i-1] + dp[i-3]) % mod
	}
	return dp[n]
}
