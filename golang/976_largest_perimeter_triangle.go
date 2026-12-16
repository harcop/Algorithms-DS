package leetcode

import "sort"

// LeetCode #976 - Largest Perimeter Triangle
//
// The longest sides are tried first, and the first triple that can close is the largest perimeter.
func largestPerimeter(nums []int) int {
	sort.Ints(nums)
	for i := len(nums) - 1; i >= 2; i-- {
		if nums[i-2]+nums[i-1] > nums[i] {
			return nums[i-2] + nums[i-1] + nums[i]
		}
	}
	return 0
}
