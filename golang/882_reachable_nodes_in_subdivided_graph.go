package leetcode

import "container/heap"

// LeetCode #882 - Reachable Nodes In Subdivided Graph
//
// Shortest paths run between the original nodes, then each edge contributes the subdivided nodes those paths can still reach.
func reachableNodes(edges [][]int, maxMoves int, n int) int {
	graph := make([][]subEdge, n)
	for _, edge := range edges {
		graph[edge[0]] = append(graph[edge[0]], subEdge{edge[1], edge[2] + 1})
		graph[edge[1]] = append(graph[edge[1]], subEdge{edge[0], edge[2] + 1})
	}
	dist := make([]int, n)
	for i := range dist {
		dist[i] = maxMoves + 1
	}
	dist[0] = 0
	queue := &reachQueue{{node: 0}}
	heap.Init(queue)
	for queue.Len() > 0 {
		cur := heap.Pop(queue).(reachItem)
		if cur.dist != dist[cur.node] {
			continue
		}
		for _, edge := range graph[cur.node] {
			next := cur.dist + edge.steps
			if next < dist[edge.to] {
				dist[edge.to] = next
				heap.Push(queue, reachItem{edge.to, next})
			}
		}
	}
	reached := 0
	for _, moves := range dist {
		if moves <= maxMoves {
			reached++
		}
	}
	for _, edge := range edges {
		from, to := 0, 0
		if dist[edge[0]] <= maxMoves {
			from = maxMoves - dist[edge[0]]
		}
		if dist[edge[1]] <= maxMoves {
			to = maxMoves - dist[edge[1]]
		}
		reached += min(edge[2], from+to)
	}
	return reached
}

type subEdge struct {
	to, steps int
}

type reachItem struct {
	node, dist int
}

type reachQueue []reachItem

func (q reachQueue) Len() int           { return len(q) }
func (q reachQueue) Less(i, j int) bool { return q[i].dist < q[j].dist }
func (q reachQueue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *reachQueue) Push(v any)        { *q = append(*q, v.(reachItem)) }
func (q *reachQueue) Pop() any {
	old := *q
	v := old[len(old)-1]
	*q = old[:len(old)-1]
	return v
}
