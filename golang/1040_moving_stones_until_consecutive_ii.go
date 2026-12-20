package leetcode

import "sort"

// LeetCode #1040 - Moving Stones Until Consecutive II
//
// The longest game leaves out one end stone, and the shortest game fills the window that already holds the most stones.
func numMovesStonesII(stones []int) []int {
	sort.Ints(stones)
	n := len(stones)
	maximum := max(stones[n-1]-stones[1]-n+2, stones[n-2]-stones[0]-n+2)
	minimum := n
	left := 0
	for right := 0; right < n; right++ {
		for stones[right]-stones[left] >= n {
			left++
		}
		already := right - left + 1
		if already == n-1 && stones[right]-stones[left] == n-2 {
			minimum = min(minimum, 2)
			continue
		}
		minimum = min(minimum, n-already)
	}
	return []int{minimum, maximum}
}
