package leetcode

import "sort"

// LeetCode #1182 - Shortest Distance to Target Color
//
// Each color keeps its sorted indices, and a query checks the nearest index on either side.
func shortestDistanceColor(colors []int, queries [][]int) []int {
	positions := [4][]int{}
	for i, color := range colors {
		positions[color] = append(positions[color], i)
	}
	answer := make([]int, len(queries))
	for q, query := range queries {
		index, list := query[0], positions[query[1]]
		if len(list) == 0 {
			answer[q] = -1
			continue
		}
		next := sort.SearchInts(list, index)
		distance := len(colors)
		if next < len(list) {
			distance = list[next] - index
		}
		if next > 0 {
			distance = min(distance, index-list[next-1])
		}
		answer[q] = distance
	}
	return answer
}
