package leetcode

// LeetCode #913 - Cat and Mouse
//
// Wins spread from the hole and from shared squares: a player takes a move into their own win, and a square whose every move is decided takes that result.
func catMouseGame(graph [][]int) int {
	const (
		draw     = 0
		mouseWin = 1
		catWin   = 2
	)
	n := len(graph)
	color := make([][][2]int, n)
	degree := make([][][2]int, n)
	for node := 0; node < n; node++ {
		color[node] = make([][2]int, n)
		degree[node] = make([][2]int, n)
	}
	for mouse := 0; mouse < n; mouse++ {
		for cat := 0; cat < n; cat++ {
			degree[mouse][cat][0] = len(graph[mouse])
			degree[mouse][cat][1] = len(graph[cat])
			for _, next := range graph[cat] {
				if next == 0 {
					degree[mouse][cat][1]--
				}
			}
		}
	}

	type position struct {
		mouse, cat, turn, result int
	}
	queue := make([]position, 0)
	for node := 0; node < n; node++ {
		for turn := 0; turn < 2; turn++ {
			color[0][node][turn] = mouseWin
			queue = append(queue, position{0, node, turn, mouseWin})
			if node > 0 {
				color[node][node][turn] = catWin
				queue = append(queue, position{node, node, turn, catWin})
			}
		}
	}

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		type parent struct{ mouse, cat, turn int }
		var parents []parent
		if current.turn == 0 {
			for _, previous := range graph[current.cat] {
				if previous == 0 {
					continue
				}
				parents = append(parents, parent{current.mouse, previous, 1})
			}
		} else {
			for _, previous := range graph[current.mouse] {
				parents = append(parents, parent{previous, current.cat, 0})
			}
		}
		for _, from := range parents {
			if color[from.mouse][from.cat][from.turn] != draw {
				continue
			}
			if current.result == from.turn+1 {
				color[from.mouse][from.cat][from.turn] = current.result
				queue = append(queue, position{from.mouse, from.cat, from.turn, current.result})
				continue
			}
			degree[from.mouse][from.cat][from.turn]--
			if degree[from.mouse][from.cat][from.turn] == 0 {
				color[from.mouse][from.cat][from.turn] = current.result
				queue = append(queue, position{from.mouse, from.cat, from.turn, current.result})
			}
		}
	}
	return color[1][2][0]
}
