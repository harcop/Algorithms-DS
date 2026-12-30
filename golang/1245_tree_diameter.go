package leetcode

// LeetCode #1245 - Tree Diameter
//
// One search finds a farthest node, and a second search from that node measures the longest path.
func treeDiameter(edges [][]int) int {
	n := len(edges) + 1
	if n <= 1 {
		return 0
	}
	graph := make([][]int, n)
	for _, edge := range edges {
		graph[edge[0]] = append(graph[edge[0]], edge[1])
		graph[edge[1]] = append(graph[edge[1]], edge[0])
	}
	farthest := func(start int) (int, int) {
		dist := make([]int, n)
		for i := range dist {
			dist[i] = -1
		}
		queue := []int{start}
		dist[start] = 0
		last := start
		for len(queue) > 0 {
			node := queue[0]
			queue = queue[1:]
			last = node
			for _, next := range graph[node] {
				if dist[next] == -1 {
					dist[next] = dist[node] + 1
					queue = append(queue, next)
				}
			}
		}
		return last, dist[last]
	}
	end, _ := farthest(0)
	_, diameter := farthest(end)
	return diameter
}
