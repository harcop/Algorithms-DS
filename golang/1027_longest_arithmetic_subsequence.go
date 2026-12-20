package leetcode

// LeetCode #1027 - Longest Arithmetic Subsequence
//
// Each index remembers the longest run that ends there for every difference seen from an earlier index.
func longestArithSeqLength(nums []int) int {
	best := 1
	runs := make([]map[int]int, len(nums))
	for i := range nums {
		runs[i] = map[int]int{}
		for j := 0; j < i; j++ {
			diff := nums[i] - nums[j]
			length := runs[j][diff] + 1
			if length < 2 {
				length = 2
			}
			if length > runs[i][diff] {
				runs[i][diff] = length
			}
			best = max(best, runs[i][diff])
		}
	}
	return best
}
