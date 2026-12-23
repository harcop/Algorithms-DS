package leetcode

// LeetCode #1094 - Car Pooling
//
// Passengers board and leave at kilometer marks, and the running occupancy must never exceed the car's capacity.
func carPooling(trips [][]int, capacity int) bool {
	change := [1001]int{}
	for _, trip := range trips {
		change[trip[1]] += trip[0]
		change[trip[2]] -= trip[0]
	}
	passengers := 0
	for _, delta := range change {
		passengers += delta
		if passengers > capacity {
			return false
		}
	}
	return true
}
