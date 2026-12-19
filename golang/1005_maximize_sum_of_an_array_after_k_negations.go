package leetcode

import "sort"

// LeetCode #1005 - Maximize Sum Of An Array After K Negations
//
// The largest magnitudes are flipped from negative first, and a leftover odd flip lands on the smallest magnitude.
func largestSumAfterKNegations(nums []int, k int) int {
	sort.Slice(nums, func(i, j int) bool {
		return absInt(nums[i]) > absInt(nums[j])
	})
	for i := range nums {
		if k > 0 && nums[i] < 0 {
			nums[i] = -nums[i]
			k--
		}
	}
	if k%2 == 1 {
		nums[len(nums)-1] = -nums[len(nums)-1]
	}
	sum := 0
	for _, value := range nums {
		sum += value
	}
	return sum
}
