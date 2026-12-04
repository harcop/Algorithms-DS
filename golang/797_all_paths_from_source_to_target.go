package leetcode

// LeetCode #797 - All Paths From Source to Target
//
// Depth-first search records every route from the first node to the last.
func allPathsSourceTarget(graph [][]int) [][]int {
	var paths [][]int
	var walk func(int, []int)
	walk = func(node int, path []int) {
		if node == len(graph)-1 {
			paths = append(paths, append([]int(nil), path...))
			return
		}
		for _, next := range graph[node] {
			walk(next, append(path, next))
		}
	}
	walk(0, []int{0})
	return paths
}
