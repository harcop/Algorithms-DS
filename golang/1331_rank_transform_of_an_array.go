package leetcode

import "sort"

// LeetCode #1331 - Rank Transform of an Array
//
// Distinct values are ranked from smallest to largest, and equal values keep the same rank.
func arrayRankTransform(arr []int) []int {
	unique := append([]int(nil), arr...)
	sort.Ints(unique)
	rank := map[int]int{}
	next := 1
	for _, value := range unique {
		if _, seen := rank[value]; seen {
			continue
		}
		rank[value] = next
		next++
	}
	answer := make([]int, len(arr))
	for i, value := range arr {
		answer[i] = rank[value]
	}
	return answer
}
