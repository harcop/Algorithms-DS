package leetcode

import "sort"

// LeetCode #1187 - Make Array Strictly Increasing
//
// For each number of replacements, the smallest possible ending value is carried forward.
func makeArrayIncreasing(arr1 []int, arr2 []int) int {
	const inf = 1 << 31
	replacements := append([]int(nil), arr2...)
	sort.Ints(replacements)
	endings := []int{-1}
	for _, value := range arr1 {
		next := make([]int, len(endings)+1)
		for i := range next {
			next[i] = inf
		}
		for used, previous := range endings {
			if previous == inf {
				continue
			}
			if value > previous {
				next[used] = min(next[used], value)
			}
			index := sort.SearchInts(replacements, previous+1)
			if index < len(replacements) {
				next[used+1] = min(next[used+1], replacements[index])
			}
		}
		endings = next
	}
	for used, ending := range endings {
		if ending != inf {
			return used
		}
	}
	return -1
}
