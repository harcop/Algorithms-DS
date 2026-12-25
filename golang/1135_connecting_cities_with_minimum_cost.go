package leetcode

import "sort"

// LeetCode #1135 - Connecting Cities With Minimum Cost
//
// Edges are taken from cheapest to dearest, and a connection is kept only when it joins two separate groups of cities.
func minimumCost(n int, connections [][]int) int {
	sort.Slice(connections, func(i, j int) bool {
		return connections[i][2] < connections[j][2]
	})
	parent := make([]int, n+1)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(city int) int {
		if parent[city] != city {
			parent[city] = find(parent[city])
		}
		return parent[city]
	}
	if n == 1 {
		return 0
	}
	cost, groups := 0, n
	for _, edge := range connections {
		left, right := find(edge[0]), find(edge[1])
		if left == right {
			continue
		}
		parent[left] = right
		cost += edge[2]
		groups--
		if groups == 1 {
			return cost
		}
	}
	return -1
}
