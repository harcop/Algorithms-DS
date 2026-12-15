package leetcode

import "sort"

// LeetCode #954 - Array of Doubled Pairs
//
// Smaller absolute values are paired first, each one claiming its double from the remaining counts.
func canReorderDoubled(arr []int) bool {
	sort.Slice(arr, func(i, j int) bool {
		return absInt(arr[i]) < absInt(arr[j])
	})
	count := map[int]int{}
	for _, value := range arr {
		count[value]++
	}
	for _, value := range arr {
		if count[value] == 0 {
			continue
		}
		count[value]--
		if count[value*2] == 0 {
			return false
		}
		count[value*2]--
	}
	return true
}
