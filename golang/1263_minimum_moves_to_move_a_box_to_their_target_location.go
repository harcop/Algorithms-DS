package leetcode

// LeetCode #1263 - Minimum Moves to Move a Box to Their Target Location
//
// A search counts only box pushes, and the player may walk freely to any side of the box between those pushes.
func minPushBox(grid [][]byte) int {
	rows, cols := len(grid), len(grid[0])
	var startR, startC, boxR, boxC, targetR, targetC int
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			switch grid[r][c] {
			case 'S':
				startR, startC = r, c
			case 'B':
				boxR, boxC = r, c
			case 'T':
				targetR, targetC = r, c
			}
		}
	}
	open := func(r, c int) bool {
		return r >= 0 && c >= 0 && r < rows && c < cols && grid[r][c] != '#'
	}
	canReach := func(fromR, fromC, toR, toC, blockR, blockC int) bool {
		seen := make([][]bool, rows)
		for i := range seen {
			seen[i] = make([]bool, cols)
		}
		queue := [][2]int{{fromR, fromC}}
		seen[fromR][fromC] = true
		for len(queue) > 0 {
			cell := queue[0]
			queue = queue[1:]
			if cell[0] == toR && cell[1] == toC {
				return true
			}
			for _, step := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nr, nc := cell[0]+step[0], cell[1]+step[1]
				if !open(nr, nc) || seen[nr][nc] || (nr == blockR && nc == blockC) {
					continue
				}
				seen[nr][nc] = true
				queue = append(queue, [2]int{nr, nc})
			}
		}
		return false
	}
	type state struct{ boxR, boxC, playerR, playerC int }
	start := state{boxR, boxC, startR, startC}
	seen := map[state]bool{start: true}
	queue := []state{start}
	for pushes := 0; len(queue) > 0; pushes++ {
		for size := len(queue); size > 0; size-- {
			current := queue[0]
			queue = queue[1:]
			if current.boxR == targetR && current.boxC == targetC {
				return pushes
			}
			for _, step := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				standR, standC := current.boxR-step[0], current.boxC-step[1]
				nextR, nextC := current.boxR+step[0], current.boxC+step[1]
				if !open(standR, standC) || !open(nextR, nextC) {
					continue
				}
				if !canReach(current.playerR, current.playerC, standR, standC, current.boxR, current.boxC) {
					continue
				}
				next := state{nextR, nextC, current.boxR, current.boxC}
				if seen[next] {
					continue
				}
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return -1
}
