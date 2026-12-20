package leetcode

import "sort"

// LeetCode #1029 - Two City Scheduling
//
// People are ordered by how much city A saves over city B, and the first half are sent to A.
func twoCitySchedCost(costs [][]int) int {
	sort.Slice(costs, func(i, j int) bool {
		return costs[i][0]-costs[i][1] < costs[j][0]-costs[j][1]
	})
	total := 0
	half := len(costs) / 2
	for i := 0; i < half; i++ {
		total += costs[i][0] + costs[i+half][1]
	}
	return total
}
