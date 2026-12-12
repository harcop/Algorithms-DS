package leetcode

// LeetCode #918 - Maximum Sum Circular Subarray
//
// The circular answer drops the weakest interior segment from the total, unless every value is negative.
func maxSubarraySumCircular(nums []int) int {
	total := 0
	maxSum, minSum := nums[0], nums[0]
	curMax, curMin := 0, 0
	for _, value := range nums {
		total += value
		curMax = max(value, curMax+value)
		maxSum = max(maxSum, curMax)
		curMin = min(value, curMin+value)
		minSum = min(minSum, curMin)
	}
	if maxSum < 0 {
		return maxSum
	}
	return max(maxSum, total-minSum)
}
