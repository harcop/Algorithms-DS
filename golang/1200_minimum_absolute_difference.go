package leetcode

import "sort"

// LeetCode #1200 - Minimum Absolute Difference
//
// After sorting, neighboring pairs are scanned and only the pairs with the smallest gap are kept.
func minimumAbsDifference(arr []int) [][]int {
	sorted := append([]int(nil), arr...)
	sort.Ints(sorted)
	smallest := sorted[1] - sorted[0]
	answer := [][]int{}
	for i := 1; i < len(sorted); i++ {
		gap := sorted[i] - sorted[i-1]
		if gap < smallest {
			smallest = gap
			answer = answer[:0]
		}
		if gap == smallest {
			answer = append(answer, []int{sorted[i-1], sorted[i]})
		}
	}
	return answer
}
