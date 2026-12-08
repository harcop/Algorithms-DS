package leetcode

// LeetCode #847 - Shortest Path Visiting All Nodes
//
// The search remembers which node it is on and which nodes it has already visited.
func shortestPathLength(graph [][]int) int {
	n := len(graph)
	full := (1 << n) - 1
	type place struct{ node, mask int }
	seen := make([][]bool, n)
	queue := make([]place, 0, n)
	for node := 0; node < n; node++ {
		seen[node] = make([]bool, 1<<n)
		mask := 1 << node
		seen[node][mask] = true
		queue = append(queue, place{node, mask})
	}
	steps := 0
	for len(queue) > 0 {
		next := make([]place, 0, len(queue))
		for _, cur := range queue {
			if cur.mask == full {
				return steps
			}
			for _, to := range graph[cur.node] {
				mask := cur.mask | (1 << to)
				if seen[to][mask] {
					continue
				}
				seen[to][mask] = true
				next = append(next, place{to, mask})
			}
		}
		queue = next
		steps++
	}
	return 0
}
