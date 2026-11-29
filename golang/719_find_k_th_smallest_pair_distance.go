package leetcode

import "sort"

// LeetCode #719 - Find K-th Smallest Pair Distance
//
// Binary search the distance, counting how many pairs sit no farther apart than the guess.
func smallestDistancePair(nums []int, k int) int {
	sort.Ints(nums)
	lo, hi := 0, nums[len(nums)-1]-nums[0]
	for lo < hi {
		mid := lo + (hi-lo)/2
		if pairsWithin(nums, mid) < k {
			lo = mid + 1
			continue
		}
		hi = mid
	}
	return lo
}

func pairsWithin(nums []int, dist int) int {
	count, right := 0, 0
	for left := range nums {
		for right < len(nums) && nums[right]-nums[left] <= dist {
			right++
		}
		count += right - left - 1
	}
	return count
}
