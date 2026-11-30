package leetcode

// LeetCode #730 - Count Different Palindromic Subsequences
//
// Matching ends double the palindromes between them, and a repeated inner letter is subtracted once.
func countPalindromicSubsequences(s string) int {
	const mod = 1_000_000_007
	n := len(s)
	dp := make([][]int, n)
	for i := range dp {
		dp[i] = make([]int, n)
		dp[i][i] = 1
	}
	between := func(left, right int) int {
		if left > right {
			return 0
		}
		return dp[left][right]
	}
	for length := 2; length <= n; length++ {
		for i := 0; i+length <= n; i++ {
			j := i + length - 1
			if s[i] != s[j] {
				dp[i][j] = between(i+1, j) + between(i, j-1) - between(i+1, j-1)
			} else {
				left, right := i+1, j-1
				for left <= right && s[left] != s[i] {
					left++
				}
				for left <= right && s[right] != s[i] {
					right--
				}
				switch {
				case left > right:
					dp[i][j] = between(i+1, j-1)*2 + 2
				case left == right:
					dp[i][j] = between(i+1, j-1)*2 + 1
				default:
					dp[i][j] = between(i+1, j-1)*2 - between(left+1, right-1)
				}
			}
			dp[i][j] = (dp[i][j]%mod + mod) % mod
		}
	}
	return dp[0][n-1]
}
