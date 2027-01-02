package leetcode

// LeetCode #1330 - Reverse Subarray To Maximize Array Value
//
// Reversing a prefix or suffix changes one border, and the best interior reverse gains twice the gap between neighboring highs and lows.
func maxValueAfterReverse(nums []int) int {
	base := 0
	for i := 1; i < len(nums); i++ {
		base += absInt(nums[i] - nums[i-1])
	}
	best := base
	for i := 0; i < len(nums)-1; i++ {
		best = max(best, base-absInt(nums[i]-nums[i+1])+absInt(nums[0]-nums[i+1]))
		best = max(best, base-absInt(nums[i]-nums[i+1])+absInt(nums[len(nums)-1]-nums[i]))
	}
	highLow, lowHigh := min(nums[0], nums[1]), max(nums[0], nums[1])
	for i := 1; i < len(nums)-1; i++ {
		highLow = max(highLow, min(nums[i], nums[i+1]))
		lowHigh = min(lowHigh, max(nums[i], nums[i+1]))
	}
	return max(best, base+2*(highLow-lowHigh))
}
