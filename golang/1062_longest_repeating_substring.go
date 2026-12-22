package leetcode

// LeetCode #1062 - Longest Repeating Substring
//
// Two suffixes are compared from every pair of starts, and a match extends the longest repeated run seen so far.
func longestRepeatingSubstring(s string) int {
	best := 0
	length := make([]int, len(s))
	for i := 1; i < len(s); i++ {
		for j := i - 1; j >= 0; j-- {
			if s[i] != s[j] {
				length[j] = 0
				continue
			}
			previous := 0
			if j > 0 {
				previous = length[j-1]
			}
			length[j] = previous + 1
			best = max(best, length[j])
		}
	}
	return best
}
