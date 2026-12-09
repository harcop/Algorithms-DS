package leetcode

import "sort"

// LeetCode #870 - Advantage Shuffle
//
// The largest remaining value is used when it can beat the next opponent, and the smallest is spent otherwise.
func advantageCount(nums1 []int, nums2 []int) []int {
	order := make([]int, len(nums2))
	for i := range order {
		order[i] = i
	}
	sort.Slice(order, func(i, j int) bool { return nums2[order[i]] < nums2[order[j]] })
	sorted := append([]int(nil), nums1...)
	sort.Ints(sorted)
	out := make([]int, len(nums1))
	low, high := 0, len(sorted)-1
	for i := len(order) - 1; i >= 0; i-- {
		at := order[i]
		if sorted[high] > nums2[at] {
			out[at] = sorted[high]
			high--
		} else {
			out[at] = sorted[low]
			low++
		}
	}
	return out
}
