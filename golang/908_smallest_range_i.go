package leetcode

// LeetCode #908 - Smallest Range I
//
// Every value can move k toward the middle, so the remaining gap is the original spread minus 2k.
func smallestRangeI(nums []int, k int) int {
	low, high := nums[0], nums[0]
	for _, value := range nums[1:] {
		low = min(low, value)
		high = max(high, value)
	}
	return max(0, high-low-2*k)
}
