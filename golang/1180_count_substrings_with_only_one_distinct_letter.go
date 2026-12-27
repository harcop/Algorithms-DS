package leetcode

// LeetCode #1180 - Count Substrings with Only One Distinct Letter
//
// A run of one letter of length L contributes L*(L+1)/2 substrings.
func countLetters(s string) int {
	total, run := 0, 1
	for i := 1; i <= len(s); i++ {
		if i < len(s) && s[i] == s[i-1] {
			run++
			continue
		}
		total += run * (run + 1) / 2
		run = 1
	}
	return total
}
