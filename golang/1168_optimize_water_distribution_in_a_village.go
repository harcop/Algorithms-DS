package leetcode

import "sort"

// LeetCode #1168 - Optimize Water Distribution in a Village
//
// A virtual well node connects to every house, and the cheapest edges that join new houses are kept.
func minCostToSupplyWater(n int, wells []int, pipes [][]int) int {
	edges := make([][]int, 0, len(pipes)+n)
	edges = append(edges, pipes...)
	for i, cost := range wells {
		edges = append(edges, []int{0, i + 1, cost})
	}
	sort.Slice(edges, func(i, j int) bool {
		return edges[i][2] < edges[j][2]
	})
	parent := make([]int, n+1)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(house int) int {
		if parent[house] != house {
			parent[house] = find(parent[house])
		}
		return parent[house]
	}
	cost, remaining := 0, n
	for _, edge := range edges {
		left, right := find(edge[0]), find(edge[1])
		if left == right {
			continue
		}
		parent[left] = right
		cost += edge[2]
		remaining--
		if remaining == 0 {
			return cost
		}
	}
	return cost
}
