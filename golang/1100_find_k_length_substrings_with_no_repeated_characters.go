package leetcode

// LeetCode #1100 - Find K-Length Substrings With No Repeated Characters
//
// A window of length k is unique exactly when it holds k distinct letters, and that count is updated as the window slides.
func numKLenSubstrNoRepeats(s string, k int) int {
	if len(s) < k {
		return 0
	}
	count := map[byte]int{}
	for i := 0; i < k; i++ {
		count[s[i]]++
	}
	answer := 0
	if len(count) == k {
		answer++
	}
	for i := k; i < len(s); i++ {
		count[s[i]]++
		count[s[i-k]]--
		if count[s[i-k]] == 0 {
			delete(count, s[i-k])
		}
		if len(count) == k {
			answer++
		}
	}
	return answer
}
