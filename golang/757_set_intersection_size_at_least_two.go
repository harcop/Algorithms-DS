package leetcode

import "sort"

// LeetCode #757 - Set Intersection Size At Least Two
//
// Intervals that end sooner are covered first, using the two rightmost points that still fall inside.
func intersectionSizeTwo(intervals [][]int) int {
	ordered := append([][]int(nil), intervals...)
	sort.Slice(ordered, func(i, j int) bool {
		if ordered[i][1] == ordered[j][1] {
			return ordered[i][0] > ordered[j][0]
		}
		return ordered[i][1] < ordered[j][1]
	})
	first, second := -1, -1
	count := 0
	for _, interval := range ordered {
		start, end := interval[0], interval[1]
		if start <= first {
			continue
		}
		if start <= second {
			count++
			first, second = second, end
			continue
		}
		count += 2
		first, second = end-1, end
	}
	return count
}
