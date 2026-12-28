package leetcode

// LeetCode #1197 - Minimum Knight Moves
//
// The target is mirrored into the first quadrant, and a breadth-first search finds the fewest moves to it.
func minKnightMoves(x int, y int) int {
	if x < 0 {
		x = -x
	}
	if y < 0 {
		y = -y
	}
	moves := [8][2]int{{1, 2}, {2, 1}, {2, -1}, {1, -2}, {-1, -2}, {-2, -1}, {-2, 1}, {-1, 2}}
	seen := map[[2]int]bool{{0, 0}: true}
	queue := [][2]int{{0, 0}}
	for steps := 0; len(queue) > 0; steps++ {
		for size := len(queue); size > 0; size-- {
			cell := queue[0]
			queue = queue[1:]
			if cell[0] == x && cell[1] == y {
				return steps
			}
			for _, move := range moves {
				next := [2]int{cell[0] + move[0], cell[1] + move[1]}
				if next[0] < -2 || next[1] < -2 || next[0] > x+2 || next[1] > y+2 || seen[next] {
					continue
				}
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return -1
}
