package leetcode

import "sort"

// LeetCode #1046 - Last Stone Weight
//
// The two heaviest stones smash, and the leftover goes back until at most one stone remains.
func lastStoneWeight(stones []int) int {
	sort.Ints(stones)
	for len(stones) > 1 {
		heavy := stones[len(stones)-1]
		light := stones[len(stones)-2]
		stones = stones[:len(stones)-2]
		if heavy == light {
			continue
		}
		stones = append(stones, heavy-light)
		sort.Ints(stones)
	}
	if len(stones) == 0 {
		return 0
	}
	return stones[0]
}
