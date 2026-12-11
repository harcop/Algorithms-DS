package leetcode

import "sort"

// LeetCode #881 - Boats to Save People
//
// The lightest person shares a boat with the heaviest person who still fits, and everyone else rides alone.
func numRescueBoats(people []int, limit int) int {
	ordered := append([]int(nil), people...)
	sort.Ints(ordered)
	boats := 0
	light, heavy := 0, len(ordered)-1
	for light <= heavy {
		if ordered[light]+ordered[heavy] <= limit {
			light++
		}
		heavy--
		boats++
	}
	return boats
}
