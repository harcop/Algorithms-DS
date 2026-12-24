package leetcode

import "sort"

// LeetCode #1101 - The Earliest Moment When Everyone Become Friends
//
// Friendships are joined in time order, and the first moment that leaves one connected group is the answer.
func earliestAcq(logs [][]int, n int) int {
	sort.Slice(logs, func(i, j int) bool {
		return logs[i][0] < logs[j][0]
	})
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(person int) int {
		if parent[person] != person {
			parent[person] = find(parent[person])
		}
		return parent[person]
	}
	groups := n
	for _, log := range logs {
		left, right := find(log[1]), find(log[2])
		if left == right {
			continue
		}
		parent[left] = right
		groups--
		if groups == 1 {
			return log[0]
		}
	}
	return -1
}
