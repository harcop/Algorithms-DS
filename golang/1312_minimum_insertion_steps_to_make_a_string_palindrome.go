package leetcode

// LeetCode #1312 - Minimum Insertion Steps to Make a String Palindrome
//
// Each unmatched pair of ends costs one insertion, and equal ends keep the cost of the inner substring.
func minInsertions(s string) int {
	n := len(s)
	dp := make([][]int, n)
	for i := range dp {
		dp[i] = make([]int, n)
	}
	for length := 2; length <= n; length++ {
		for left := 0; left+length-1 < n; left++ {
			right := left + length - 1
			if s[left] == s[right] {
				dp[left][right] = dp[left+1][right-1]
				continue
			}
			dp[left][right] = 1 + min(dp[left+1][right], dp[left][right-1])
		}
	}
	return dp[0][n-1]
}
