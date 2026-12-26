package leetcode

// LeetCode #1144 - Decrease Elements To Make Array Zigzag
//
// Even indices and odd indices are each tried as the low points, and only those low points are decreased.
func movesToMakeZigzag(nums []int) int {
	cost := [2]int{}
	for low := 0; low < 2; low++ {
		for i := low; i < len(nums); i += 2 {
			need := 0
			if i > 0 && nums[i] >= nums[i-1] {
				need = nums[i] - nums[i-1] + 1
			}
			if i+1 < len(nums) && nums[i] >= nums[i+1] && nums[i]-nums[i+1]+1 > need {
				need = nums[i] - nums[i+1] + 1
			}
			cost[low] += need
		}
	}
	if cost[0] < cost[1] {
		return cost[0]
	}
	return cost[1]
}
