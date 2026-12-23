package leetcode

import "sort"

// LeetCode #1090 - Largest Values From Labels
//
// Items are taken from largest value to smallest, and a label is skipped once it has already been used the allowed number of times.
func largestValsFromLabels(values []int, labels []int, numWanted int, useLimit int) int {
	items := make([]int, len(values))
	for i := range items {
		items[i] = i
	}
	sort.Slice(items, func(i, j int) bool {
		return values[items[i]] > values[items[j]]
	})
	used := map[int]int{}
	sum, taken := 0, 0
	for _, index := range items {
		if taken == numWanted {
			break
		}
		label := labels[index]
		if used[label] == useLimit {
			continue
		}
		used[label]++
		sum += values[index]
		taken++
	}
	return sum
}
