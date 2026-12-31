package leetcode

// LeetCode #1278 - Palindrome Partitioning III
//
// Every substring records the changes needed to become a palindrome, and prefixes are split into k such pieces at the lowest cost.
func palindromePartition(s string, k int) int {
	n := len(s)
	cost := make([][]int, n)
	for i := range cost {
		cost[i] = make([]int, n)
	}
	for length := 2; length <= n; length++ {
		for left := 0; left+length-1 < n; left++ {
			right := left + length - 1
			cost[left][right] = cost[left+1][right-1]
			if s[left] != s[right] {
				cost[left][right]++
			}
		}
	}
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, k+1)
		for j := range dp[i] {
			dp[i][j] = n
		}
	}
	dp[0][0] = 0
	for parts := 1; parts <= k; parts++ {
		for end := parts; end <= n; end++ {
			for start := parts - 1; start < end; start++ {
				dp[end][parts] = min(dp[end][parts], dp[start][parts-1]+cost[start][end-1])
			}
		}
	}
	return dp[n][k]
}
