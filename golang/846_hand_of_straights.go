package leetcode

import "sort"

// LeetCode #846 - Hand of Straights
//
// Each leftover card starts a run of the required length, using one card of each following value.
func isNStraightHand(hand []int, groupSize int) bool {
	if len(hand)%groupSize != 0 {
		return false
	}
	count := map[int]int{}
	for _, card := range hand {
		count[card]++
	}
	ordered := append([]int(nil), hand...)
	sort.Ints(ordered)
	for _, card := range ordered {
		if count[card] == 0 {
			continue
		}
		for next := card; next < card+groupSize; next++ {
			if count[next] == 0 {
				return false
			}
			count[next]--
		}
	}
	return true
}
