package leetcode

// LeetCode #915 - Partition Array into Disjoint Intervals
//
// The cut advances when a later value falls below the left side's max, and that max then includes everything seen so far.
func partitionDisjoint(nums []int) int {
	leftMax, seenMax := nums[0], nums[0]
	split := 0
	for i := 1; i < len(nums); i++ {
		seenMax = max(seenMax, nums[i])
		if nums[i] < leftMax {
			split = i
			leftMax = seenMax
		}
	}
	return split + 1
}
