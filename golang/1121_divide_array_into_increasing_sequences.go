package leetcode

// LeetCode #1121 - Divide Array Into Increasing Sequences
//
// Equal values must sit in different subsequences, so the longest run times k cannot exceed the array length.
func canDivideIntoSubsequences(nums []int, k int) bool {
	run, prev := 0, 0
	for _, value := range nums {
		if value == prev {
			run++
		} else {
			run = 1
			prev = value
		}
		if run*k > len(nums) {
			return false
		}
	}
	return true
}
