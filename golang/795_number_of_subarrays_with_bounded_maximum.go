package leetcode

// LeetCode #795 - Number of Subarrays with Bounded Maximum
//
// The subarrays whose maximum sits inside the range are those capped by the high end, minus those capped below the low end.
func numSubarrayBoundedMax(nums []int, left int, right int) int {
	return subarraysAtMost(nums, right) - subarraysAtMost(nums, left-1)
}

func subarraysAtMost(nums []int, bound int) int {
	total, run := 0, 0
	for _, value := range nums {
		if value <= bound {
			run++
		} else {
			run = 0
		}
		total += run
	}
	return total
}
