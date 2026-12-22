package leetcode

// LeetCode #1063 - Number of Valid Subarrays
//
// A subarray stays valid until a later value drops below its leftmost element, so a decreasing stack measures how far each start can reach.
func validSubarrays(nums []int) int {
	stack := []int{}
	count := 0
	for i := len(nums) - 1; i >= 0; i-- {
		for len(stack) > 0 && nums[stack[len(stack)-1]] >= nums[i] {
			stack = stack[:len(stack)-1]
		}
		end := len(nums)
		if len(stack) > 0 {
			end = stack[len(stack)-1]
		}
		count += end - i
		stack = append(stack, i)
	}
	return count
}
