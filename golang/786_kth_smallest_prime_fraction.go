package leetcode

import "sort"

// LeetCode #786 - K-th Smallest Prime Fraction
//
// The fractions are ordered by cross-multiplication, and the kth one is kept.
func kthSmallestPrimeFraction(arr []int, k int) []int {
	pairs := make([][2]int, 0, len(arr)*len(arr))
	for i := 0; i < len(arr); i++ {
		for j := i + 1; j < len(arr); j++ {
			pairs = append(pairs, [2]int{arr[i], arr[j]})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		return int64(pairs[i][0])*int64(pairs[j][1]) < int64(pairs[j][0])*int64(pairs[i][1])
	})
	return []int{pairs[k-1][0], pairs[k-1][1]}
}
