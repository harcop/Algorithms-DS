package leetcode

// LeetCode #1150 - Check If a Number Is Majority Element in a Sorted Array
//
// The first occurrence of target is found, and the value half a length later must still be target.
func isMajorityElement(nums []int, target int) bool {
	left, right := 0, len(nums)
	for left < right {
		mid := (left + right) / 2
		if nums[mid] >= target {
			right = mid
			continue
		}
		left = mid + 1
	}
	probe := left + len(nums)/2
	return probe < len(nums) && nums[probe] == target
}
