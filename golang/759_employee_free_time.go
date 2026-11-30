package leetcode

import "sort"

// LeetCode #759 - Employee Free Time
//
// Busy intervals are merged, and every gap left between them is common free time.
func employeeFreeTime(schedule [][][]int) [][]int {
	var busy [][2]int
	for _, employee := range schedule {
		for _, interval := range employee {
			busy = append(busy, [2]int{interval[0], interval[1]})
		}
	}
	if len(busy) == 0 {
		return nil
	}
	sort.Slice(busy, func(i, j int) bool {
		if busy[i][0] == busy[j][0] {
			return busy[i][1] < busy[j][1]
		}
		return busy[i][0] < busy[j][0]
	})
	var free [][]int
	end := busy[0][1]
	for _, interval := range busy[1:] {
		if interval[0] > end {
			free = append(free, []int{end, interval[0]})
		}
		end = max(end, interval[1])
	}
	return free
}
