package leetcode

// LeetCode #1129 - Shortest Path with Alternating Colors
//
// A node may be reached once by each incoming color, and breadth-first search flips the color on every hop.
func shortestAlternatingPaths(n int, redEdges [][]int, blueEdges [][]int) []int {
	graph := [2][][]int{}
	for color := range graph {
		graph[color] = make([][]int, n)
	}
	for _, edge := range redEdges {
		graph[0][edge[0]] = append(graph[0][edge[0]], edge[1])
	}
	for _, edge := range blueEdges {
		graph[1][edge[0]] = append(graph[1][edge[0]], edge[1])
	}
	type state struct {
		node  int
		color int
	}
	queue := []state{{0, 0}, {0, 1}}
	seen := make([][2]bool, n)
	seen[0][0], seen[0][1] = true, true
	answer := make([]int, n)
	for i := range answer {
		answer[i] = -1
	}
	distance := 0
	for len(queue) > 0 {
		for size := len(queue); size > 0; size-- {
			current := queue[0]
			queue = queue[1:]
			if answer[current.node] == -1 {
				answer[current.node] = distance
			}
			nextColor := current.color ^ 1
			for _, next := range graph[nextColor][current.node] {
				if seen[next][nextColor] {
					continue
				}
				seen[next][nextColor] = true
				queue = append(queue, state{next, nextColor})
			}
		}
		distance++
	}
	return answer
}
