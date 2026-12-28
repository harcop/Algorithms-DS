package leetcode

// LeetCode #1192 - Critical Connections in a Network
//
// A depth-first search marks an edge critical when the child side cannot reach the parent or any earlier server.
func criticalConnections(n int, connections [][]int) [][]int {
	graph := make([][]int, n)
	for _, edge := range connections {
		graph[edge[0]] = append(graph[edge[0]], edge[1])
		graph[edge[1]] = append(graph[edge[1]], edge[0])
	}
	order := make([]int, n)
	lowest := make([]int, n)
	clock := 0
	answer := [][]int{}
	var visit func(server, parent int)
	visit = func(server, parent int) {
		clock++
		order[server], lowest[server] = clock, clock
		for _, next := range graph[server] {
			if next == parent {
				continue
			}
			if order[next] != 0 {
				lowest[server] = min(lowest[server], order[next])
				continue
			}
			visit(next, server)
			lowest[server] = min(lowest[server], lowest[next])
			if lowest[next] > order[server] {
				answer = append(answer, []int{server, next})
			}
		}
	}
	visit(0, -1)
	return answer
}
