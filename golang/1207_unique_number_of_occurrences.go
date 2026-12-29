package leetcode

// LeetCode #1207 - Unique Number of Occurrences
//
// Each value's count is recorded, and a repeated count means the occurrences are not unique.
func uniqueOccurrences(arr []int) bool {
	counts := map[int]int{}
	for _, value := range arr {
		counts[value]++
	}
	seen := map[int]bool{}
	for _, count := range counts {
		if seen[count] {
			return false
		}
		seen[count] = true
	}
	return true
}
