package leetcode

// LeetCode #1259 - Handshakes That Don't Cross
//
// One person shakes with a partner an even distance away, and the two arcs that remain are independent Catalan counts.
func numberOfWays(numPeople int) int {
	const mod = 1_000_000_007
	pairs := numPeople / 2
	dp := make([]int, pairs+1)
	dp[0] = 1
	for n := 1; n <= pairs; n++ {
		for left := 0; left < n; left++ {
			dp[n] = (dp[n] + dp[left]*dp[n-1-left]) % mod
		}
	}
	return dp[pairs]
}
