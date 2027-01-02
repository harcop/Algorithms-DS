package leetcode

import "sort"

// LeetCode #1338 - Reduce Array Size to The Half
//
// The most frequent values are removed first until at least half of the array is gone.
func minSetSize(arr []int) int {
	freq := map[int]int{}
	for _, value := range arr {
		freq[value]++
	}
	counts := make([]int, 0, len(freq))
	for _, count := range freq {
		counts = append(counts, count)
	}
	sort.Sort(sort.Reverse(sort.IntSlice(counts)))
	removed, chosen := 0, 0
	for _, count := range counts {
		removed += count
		chosen++
		if removed >= len(arr)/2 {
			return chosen
		}
	}
	return chosen
}
