package leetcode

import "sort"

// LeetCode #910 - Smallest Range II
//
// After sorting, one split adds k on the left and subtracts k on the right, and the best split has the smallest resulting spread.
func smallestRangeII(nums []int, k int) int {
	sort.Ints(nums)
	n := len(nums)
	best := nums[n-1] - nums[0]
	for i := 0; i < n-1; i++ {
		high := max(nums[n-1]-k, nums[i]+k)
		low := min(nums[0]+k, nums[i+1]-k)
		best = min(best, high-low)
	}
	return best
}
