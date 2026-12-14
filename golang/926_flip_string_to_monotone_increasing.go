package leetcode

// LeetCode #926 - Flip String to Monotone Increasing
//
// A zero is either flipped, or it ends the prefix of ones that would be flipped instead.
func minFlipsMonoIncr(s string) int {
	flips, ones := 0, 0
	for i := 0; i < len(s); i++ {
		if s[i] == '1' {
			ones++
			continue
		}
		flips = min(flips+1, ones)
	}
	return flips
}
