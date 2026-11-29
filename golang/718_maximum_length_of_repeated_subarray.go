package leetcode

// LeetCode #718 - Maximum Length of Repeated Subarray
//
// A match extends the diagonal behind it, and a mismatch starts the run over.
func findLength(nums1, nums2 []int) int {
	dp := make([]int, len(nums2)+1)
	best := 0
	for _, value := range nums1 {
		for j := len(nums2) - 1; j >= 0; j-- {
			if value == nums2[j] {
				dp[j+1] = dp[j] + 1
				best = max(best, dp[j+1])
				continue
			}
			dp[j+1] = 0
		}
	}
	return best
}
