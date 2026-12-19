package leetcode

// LeetCode #1011 - Capacity To Ship Packages Within D Days
//
// The smallest capacity is found by binary search, and a capacity works when the packages fit into the given number of days.
func shipWithinDays(weights []int, days int) int {
	low, high := 0, 0
	for _, weight := range weights {
		low = max(low, weight)
		high += weight
	}
	for low < high {
		capacity := (low + high) / 2
		if canShipPackages(weights, days, capacity) {
			high = capacity
			continue
		}
		low = capacity + 1
	}
	return low
}

func canShipPackages(weights []int, days int, capacity int) bool {
	used, load := 1, 0
	for _, weight := range weights {
		if load+weight > capacity {
			used++
			load = 0
		}
		load += weight
	}
	return used <= days
}
