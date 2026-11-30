package leetcode

// LeetCode #743 - Network Delay Time
//
// Dijkstra starts at the signal, and the answer is the last node that receives it.
func networkDelayTime(times [][]int, n int, k int) int {
	const far = 1 << 30
	graph := make([][][2]int, n+1)
	for _, edge := range times {
		graph[edge[0]] = append(graph[edge[0]], [2]int{edge[1], edge[2]})
	}
	dist := make([]int, n+1)
	for i := range dist {
		dist[i] = far
	}
	dist[k] = 0
	used := make([]bool, n+1)
	for step := 0; step < n; step++ {
		u := 0
		for node := 1; node <= n; node++ {
			if !used[node] && (u == 0 || dist[node] < dist[u]) {
				u = node
			}
		}
		if dist[u] == far {
			break
		}
		used[u] = true
		for _, edge := range graph[u] {
			if dist[u]+edge[1] < dist[edge[0]] {
				dist[edge[0]] = dist[u] + edge[1]
			}
		}
	}
	slowest := 0
	for node := 1; node <= n; node++ {
		if dist[node] == far {
			return -1
		}
		slowest = max(slowest, dist[node])
	}
	return slowest
}
