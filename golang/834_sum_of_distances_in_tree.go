package leetcode

// LeetCode #834 - Sum of Distances in Tree
//
// Distances are summed from one root, then moving the root to a child adds the nodes outside its subtree and drops those inside.
func sumOfDistancesInTree(n int, edges [][]int) []int {
	graph := make([][]int, n)
	for _, edge := range edges {
		graph[edge[0]] = append(graph[edge[0]], edge[1])
		graph[edge[1]] = append(graph[edge[1]], edge[0])
	}
	size := make([]int, n)
	var walk func(node, parent int) int
	walk = func(node, parent int) int {
		size[node] = 1
		down := 0
		for _, next := range graph[node] {
			if next == parent {
				continue
			}
			down += walk(next, node) + size[next]
			size[node] += size[next]
		}
		return down
	}
	ans := make([]int, n)
	ans[0] = walk(0, -1)
	var reroot func(node, parent int)
	reroot = func(node, parent int) {
		for _, next := range graph[node] {
			if next == parent {
				continue
			}
			ans[next] = ans[node] - size[next] + n - size[next]
			reroot(next, node)
		}
	}
	reroot(0, -1)
	return ans
}
