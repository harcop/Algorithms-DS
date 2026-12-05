package leetcode

// LeetCode #802 - Find Eventual Safe States
//
// A node is safe when every path out of it reaches a terminal node instead of a cycle.
func eventualSafeNodes(graph [][]int) []int {
	color := make([]int, len(graph))
	var safe func(int) bool
	safe = func(node int) bool {
		if color[node] != 0 {
			return color[node] == 2
		}
		color[node] = 1
		for _, next := range graph[node] {
			if !safe(next) {
				return false
			}
		}
		color[node] = 2
		return true
	}
	var nodes []int
	for node := range graph {
		if safe(node) {
			nodes = append(nodes, node)
		}
	}
	return nodes
}
