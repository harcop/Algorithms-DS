package leetcode

import "sort"

// LeetCode #945 - Minimum Increment to Make Array Unique
//
// After sorting, a value that collides with the previous taken number is raised to one past it.
func minIncrementForUnique(nums []int) int {
	sort.Ints(nums)
	moves := 0
	taken := nums[0]
	for _, value := range nums[1:] {
		if value <= taken {
			taken++
			moves += taken - value
			continue
		}
		taken = value
	}
	return moves
}
