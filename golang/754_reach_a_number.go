package leetcode

// LeetCode #754 - Reach a Number
//
// The smallest n whose triangular number reaches the target and leaves an even gap works, because flipping a step saves twice that step.
func reachNumber(target int) int {
	if target < 0 {
		target = -target
	}
	step, sum := 0, 0
	for sum < target || (sum-target)%2 != 0 {
		step++
		sum += step
	}
	return step
}
