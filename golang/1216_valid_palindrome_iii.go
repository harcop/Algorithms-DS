package leetcode

// LeetCode #1216 - Valid Palindrome III
//
// The longest palindromic subsequence is found by dynamic programming, and the letters outside it must fit within k.
func isValidPalindrome(s string, k int) bool {
	n := len(s)
	length := make([][]int, n)
	for i := range length {
		length[i] = make([]int, n)
		length[i][i] = 1
	}
	for span := 2; span <= n; span++ {
		for left := 0; left+span-1 < n; left++ {
			right := left + span - 1
			if s[left] == s[right] {
				length[left][right] = length[left+1][right-1] + 2
				continue
			}
			length[left][right] = max(length[left+1][right], length[left][right-1])
		}
	}
	return n-length[0][n-1] <= k
}
