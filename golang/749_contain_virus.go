package leetcode

// LeetCode #749 - Contain Virus
//
// The region threatening the most healthy cells is walled off, then every other region spreads.
func containVirus(isInfected [][]int) int {
	m, n := len(isInfected), len(isInfected[0])
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	walls := 0
	for {
		visited := make([][]bool, m)
		for r := range visited {
			visited[r] = make([]bool, n)
		}
		var regions [][][2]int
		var threats []map[[2]int]int
		for r := 0; r < m; r++ {
			for c := 0; c < n; c++ {
				if isInfected[r][c] != 1 || visited[r][c] {
					continue
				}
				queue := [][2]int{{r, c}}
				visited[r][c] = true
				var cells [][2]int
				threat := map[[2]int]int{}
				for len(queue) > 0 {
					cur := queue[0]
					queue = queue[1:]
					cells = append(cells, cur)
					for _, d := range dirs {
						nr, nc := cur[0]+d[0], cur[1]+d[1]
						if nr < 0 || nc < 0 || nr >= m || nc >= n {
							continue
						}
						if isInfected[nr][nc] == 1 && !visited[nr][nc] {
							visited[nr][nc] = true
							queue = append(queue, [2]int{nr, nc})
							continue
						}
						if isInfected[nr][nc] == 0 {
							threat[[2]int{nr, nc}]++
						}
					}
				}
				regions = append(regions, cells)
				threats = append(threats, threat)
			}
		}
		if len(regions) == 0 {
			break
		}
		best := 0
		for i := 1; i < len(regions); i++ {
			if len(threats[i]) > len(threats[best]) {
				best = i
			}
		}
		if len(threats[best]) == 0 {
			break
		}
		for _, count := range threats[best] {
			walls += count
		}
		for _, cell := range regions[best] {
			isInfected[cell[0]][cell[1]] = -1
		}
		for i, threat := range threats {
			if i == best {
				continue
			}
			for cell := range threat {
				isInfected[cell[0]][cell[1]] = 1
			}
		}
	}
	return walls
}
