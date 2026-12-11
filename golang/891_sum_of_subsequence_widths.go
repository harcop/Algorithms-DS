package leetcode

import "sort"

// LeetCode #891 - Sum of Subsequence Widths
//
// After sorting, each value is the maximum of the subsets to its left and the minimum of the subsets to its right.
func sumSubseqWidths(nums []int) int {
	const mod = int64(1_000_000_007)
	ordered := append([]int(nil), nums...)
	sort.Ints(ordered)
	var width, power int64 = 0, 1
	for _, value := range ordered {
		width = (width + int64(value)*power) % mod
		power = power * 2 % mod
	}
	power = 1
	for i := len(ordered) - 1; i >= 0; i-- {
		width = (width - int64(ordered[i])*power) % mod
		power = power * 2 % mod
	}
	return int((width + mod) % mod)
}
