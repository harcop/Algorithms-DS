package leetcode

import "sort"

// LeetCode #1202 - Smallest String With Swaps
//
// Indices joined by swaps form a group, and each group's letters are sorted and placed back in index order.
func smallestStringWithSwaps(s string, pairs [][]int) string {
	parent := make([]int, len(s))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	for _, pair := range pairs {
		parent[find(pair[0])] = find(pair[1])
	}
	groups := map[int][]int{}
	for i := range s {
		root := find(i)
		groups[root] = append(groups[root], i)
	}
	result := []byte(s)
	for _, indices := range groups {
		letters := make([]byte, len(indices))
		for i, index := range indices {
			letters[i] = s[index]
		}
		sort.Slice(letters, func(i, j int) bool { return letters[i] < letters[j] })
		for i, index := range indices {
			result[index] = letters[i]
		}
	}
	return string(result)
}
