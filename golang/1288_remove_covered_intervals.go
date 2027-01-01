package leetcode

import "sort"

// LeetCode #1288 - Remove Covered Intervals
//
// Intervals are ordered by start, with longer ones first on a tie, and a later interval remains only when it ends farther right.
func removeCoveredIntervals(intervals [][]int) int {
	sort.Slice(intervals, func(i, j int) bool {
		if intervals[i][0] == intervals[j][0] {
			return intervals[i][1] > intervals[j][1]
		}
		return intervals[i][0] < intervals[j][0]
	})
	remaining, farthest := 0, 0
	for _, interval := range intervals {
		if interval[1] > farthest {
			remaining++
			farthest = interval[1]
		}
	}
	return remaining
}
