package leetcode

import (
	"math"
	"sort"
)

// LeetCode #996 - Number of Squareful Arrays
//
// Permutations are built so each adjacent pair sums to a square, and equal numbers keep their original order.
func numSquarefulPerms(nums []int) int {
	sort.Ints(nums)
	used := make([]bool, len(nums))
	var arrange func(int, int) int
	arrange = func(previous, placed int) int {
		if placed == len(nums) {
			return 1
		}
		ways := 0
		for i, value := range nums {
			if used[i] || (i > 0 && value == nums[i-1] && !used[i-1]) {
				continue
			}
			if placed > 0 && !sumsToSquare(previous+value) {
				continue
			}
			used[i] = true
			ways += arrange(value, placed+1)
			used[i] = false
		}
		return ways
	}
	return arrange(0, 0)
}

func sumsToSquare(total int) bool {
	root := int(math.Sqrt(float64(total)))
	return root*root == total || (root+1)*(root+1) == total
}
