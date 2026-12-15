package leetcode

// LeetCode #952 - Largest Component Size by Common Factor
//
// A number is joined to each of its factors, so numbers that share a factor land in the same component.
func largestComponentSize(nums []int) int {
	maxValue := 0
	for _, value := range nums {
		maxValue = max(maxValue, value)
	}
	parent := make([]int, maxValue+1)
	for i := range parent {
		parent[i] = i
	}
	find := func(node int) int {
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
	for _, value := range nums {
		for factor := 2; factor*factor <= value; factor++ {
			if value%factor == 0 {
				union(value, factor)
				union(value, value/factor)
			}
		}
	}
	count := map[int]int{}
	best := 0
	for _, value := range nums {
		if value == 1 {
			best = max(best, 1)
			continue
		}
		root := find(value)
		count[root]++
		best = max(best, count[root])
	}
	return best
}
