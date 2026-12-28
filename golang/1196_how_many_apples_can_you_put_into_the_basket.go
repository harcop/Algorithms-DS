package leetcode

import "sort"

// LeetCode #1196 - How Many Apples Can You Put into the Basket
//
// The lightest apples go in first until the basket's 5000-unit limit is used up.
func maxNumberOfApples(weight []int) int {
	sorted := append([]int(nil), weight...)
	sort.Ints(sorted)
	remaining := 5000
	for i, value := range sorted {
		remaining -= value
		if remaining < 0 {
			return i
		}
	}
	return len(sorted)
}
