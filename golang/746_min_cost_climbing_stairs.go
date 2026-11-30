package leetcode

// LeetCode #746 - Min Cost Climbing Stairs
//
// Paying for a step climbs one or two stairs, and the cheaper arrival is kept.
func minCostClimbingStairs(cost []int) int {
	prev2, prev1 := 0, 0
	for _, step := range cost {
		prev2, prev1 = prev1, step+min(prev2, prev1)
	}
	return min(prev2, prev1)
}
