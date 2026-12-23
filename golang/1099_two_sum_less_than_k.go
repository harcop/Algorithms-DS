package leetcode

import "sort"

// LeetCode #1099 - Two Sum Less Than K
//
// After sorting, a small pair sum moves the left end forward and a large pair sum moves the right end backward.
func twoSumLessThanK(nums []int, k int) int {
	sort.Ints(nums)
	best := -1
	for left, right := 0, len(nums)-1; left < right; {
		sum := nums[left] + nums[right]
		if sum < k {
			best = max(best, sum)
			left++
			continue
		}
		right--
	}
	return best
}
