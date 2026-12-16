package leetcode

// LeetCode #962 - Maximum Width Ramp
//
// A decreasing stack keeps candidate left ends, and a right-to-left scan pairs each with the farthest valid right end.
func maxWidthRamp(nums []int) int {
	stack := make([]int, 0)
	for i, value := range nums {
		if len(stack) == 0 || nums[stack[len(stack)-1]] > value {
			stack = append(stack, i)
		}
	}
	best := 0
	for right := len(nums) - 1; right >= 0 && len(stack) > 0; right-- {
		for len(stack) > 0 && nums[stack[len(stack)-1]] <= nums[right] {
			best = max(best, right-stack[len(stack)-1])
			stack = stack[:len(stack)-1]
		}
	}
	return best
}
