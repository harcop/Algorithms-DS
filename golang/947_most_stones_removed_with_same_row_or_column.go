package leetcode

// LeetCode #947 - Most Stones Removed with Same Row or Column
//
// Stones that share a row or column are one component, and every stone but one can leave each component.
func removeStones(stones [][]int) int {
	parent := map[int]int{}
	find := func(node int) int {
		if _, ok := parent[node]; !ok {
			parent[node] = node
			return node
		}
		for parent[node] != node {
			parent[node] = parent[parent[node]]
			node = parent[node]
		}
		return node
	}
	union := func(a, b int) {
		pa, pb := find(a), find(b)
		if pa != pb {
			parent[pa] = pb
		}
	}
	for _, stone := range stones {
		union(stone[0], stone[1]+10001)
	}
	roots := map[int]struct{}{}
	for _, stone := range stones {
		roots[find(stone[0])] = struct{}{}
	}
	return len(stones) - len(roots)
}
