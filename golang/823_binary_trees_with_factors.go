package leetcode

import "sort"

// LeetCode #823 - Binary Trees With Factors
//
// A value becomes a parent once for every ordered pair of factors that multiply to it.
func numFactoredBinaryTrees(arr []int) int {
	const mod = 1_000_000_007
	sort.Ints(arr)
	ways := map[int]int{}
	for _, value := range arr {
		ways[value] = 1
	}
	for _, value := range arr {
		for _, left := range arr {
			if left >= value {
				break
			}
			if value%left != 0 {
				continue
			}
			rightWays, ok := ways[value/left]
			if !ok {
				continue
			}
			ways[value] = int((int64(ways[value]) + int64(ways[left])*int64(rightWays)) % mod)
		}
	}
	total := 0
	for _, value := range arr {
		total = (total + ways[value]) % mod
	}
	return total
}
