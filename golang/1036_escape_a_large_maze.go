package leetcode

// LeetCode #1036 - Escape a Large Maze
//
// Two hundred blocked cells can seal only a small pocket, so a walk that leaves that pocket, or reaches the other point, can escape.
func isEscapePossible(blocked [][]int, source []int, target []int) bool {
	walls := map[[2]int]bool{}
	for _, cell := range blocked {
		walls[[2]int{cell[0], cell[1]}] = true
	}
	return canLeavePocket(walls, source, target) && canLeavePocket(walls, target, source)
}

func canLeavePocket(walls map[[2]int]bool, start []int, goal []int) bool {
	const side = 1000000
	limit := len(walls) * (len(walls) - 1) / 2
	if limit < 1 {
		limit = 1
	}
	seen := map[[2]int]bool{}
	queue := [][2]int{{start[0], start[1]}}
	seen[[2]int{start[0], start[1]}] = true
	directions := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		cell := queue[0]
		queue = queue[1:]
		if cell[0] == goal[0] && cell[1] == goal[1] {
			return true
		}
		if len(seen) > limit {
			return true
		}
		for _, direction := range directions {
			row, col := cell[0]+direction[0], cell[1]+direction[1]
			next := [2]int{row, col}
			if row < 0 || col < 0 || row >= side || col >= side || walls[next] || seen[next] {
				continue
			}
			seen[next] = true
			queue = append(queue, next)
		}
	}
	return false
}
