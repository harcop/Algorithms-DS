package leetcode

// LeetCode #1246 - Palindrome Removal
//
// Each subarray is cleared by removing a palindrome that starts at its left end, possibly after the matching inner part is gone.
func minMovesPalindrome(arr []int) int {
	n := len(arr)
	dp := make([][]int, n)
	for i := range dp {
		dp[i] = make([]int, n)
		dp[i][i] = 1
	}
	for i := 0; i+1 < n; i++ {
		if arr[i] == arr[i+1] {
			dp[i][i+1] = 1
			continue
		}
		dp[i][i+1] = 2
	}
	for length := 3; length <= n; length++ {
		for left := 0; left+length-1 < n; left++ {
			right := left + length - 1
			dp[left][right] = dp[left+1][right] + 1
			if arr[left] == arr[right] {
				dp[left][right] = min(dp[left][right], dp[left+1][right-1])
			}
			for mid := left + 1; mid < right; mid++ {
				if arr[left] != arr[mid] {
					continue
				}
				inner := 1
				if mid > left+1 {
					inner = dp[left+1][mid-1]
				}
				dp[left][right] = min(dp[left][right], inner+dp[mid+1][right])
			}
		}
	}
	return dp[0][n-1]
}
