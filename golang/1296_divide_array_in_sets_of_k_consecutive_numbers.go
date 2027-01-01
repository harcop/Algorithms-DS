package leetcode

import "sort"

// LeetCode #1296 - Divide Array in Sets of K Consecutive Numbers
//
// The smallest leftover value starts a run of k consecutive numbers, and a missing successor means the split is impossible.
func isPossibleDivide(nums []int, k int) bool {
	if len(nums)%k != 0 {
		return false
	}
	count := map[int]int{}
	for _, value := range nums {
		count[value]++
	}
	ordered := append([]int(nil), nums...)
	sort.Ints(ordered)
	for _, value := range ordered {
		if count[value] == 0 {
			continue
		}
		for next := value; next < value+k; next++ {
			if count[next] == 0 {
				return false
			}
			count[next]--
		}
	}
	return true
}
