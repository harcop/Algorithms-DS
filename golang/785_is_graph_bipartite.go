package leetcode

// LeetCode #785 - Is Graph Bipartite?
//
// Coloring the two ends of every edge differently fails exactly when the graph is not bipartite.
func isBipartite(graph [][]int) bool {
	color := make([]int, len(graph))
	var paint func(int, int) bool
	paint = func(node, c int) bool {
		if color[node] != 0 {
			return color[node] == c
		}
		color[node] = c
		for _, next := range graph[node] {
			if !paint(next, -c) {
				return false
			}
		}
		return true
	}
	for node := range graph {
		if color[node] == 0 && !paint(node, 1) {
			return false
		}
	}
	return true
}
