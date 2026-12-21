package leetcode

// LeetCode #1043 - Partition Array for Maximum Sum
//
// Each prefix ends with a block of at most k elements, and that block is worth its maximum times its length.
func maxSumAfterPartitioning(arr []int, k int) int {
	best := make([]int, len(arr)+1)
	for end := 1; end <= len(arr); end++ {
		windowMax := 0
		for length := 1; length <= k && length <= end; length++ {
			windowMax = max(windowMax, arr[end-length])
			best[end] = max(best[end], best[end-length]+windowMax*length)
		}
	}
	return best[len(arr)]
}
