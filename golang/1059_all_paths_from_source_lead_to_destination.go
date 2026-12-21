package leetcode

// LeetCode #1059 - All Paths from Source Lead to Destination
//
// A walk from the source succeeds only when every branch ends at the destination and no branch circles back.
func leadsToDestination(n int, edges [][]int, source int, destination int) bool {
	graph := make([][]int, n)
	for _, edge := range edges {
		graph[edge[0]] = append(graph[edge[0]], edge[1])
	}
	state := make([]int, n)
	var walk func(int) bool
	walk = func(node int) bool {
		if state[node] != 0 {
			return state[node] == 2
		}
		if len(graph[node]) == 0 {
			return node == destination
		}
		if node == destination {
			return false
		}
		state[node] = 1
		for _, next := range graph[node] {
			if !walk(next) {
				return false
			}
		}
		state[node] = 2
		return true
	}
	return walk(source)
}
