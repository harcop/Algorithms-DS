package leetcode

// LeetCode #830 - Positions of Large Groups
//
// A run of three or more identical letters records its first and last index.
func largeGroupPositions(s string) [][]int {
	var groups [][]int
	start := 0
	for i := 1; i <= len(s); i++ {
		if i < len(s) && s[i] == s[start] {
			continue
		}
		if i-start >= 3 {
			groups = append(groups, []int{start, i - 1})
		}
		start = i
	}
	return groups
}
