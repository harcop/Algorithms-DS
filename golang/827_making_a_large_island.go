package leetcode

// LeetCode #827 - Making A Large Island
//
// Islands are labeled by size, and changing one water cell joins the distinct islands around it.
func largestIsland(grid [][]int) int {
	n := len(grid)
	label := make([][]int, n)
	for r := range label {
		label[r] = make([]int, n)
	}
	sizes := []int{0}
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	best := 0
	id := 0
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if grid[r][c] != 1 || label[r][c] != 0 {
				continue
			}
			id++
			size := 0
			stack := [][2]int{{r, c}}
			label[r][c] = id
			for len(stack) > 0 {
				cur := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				size++
				for _, d := range dirs {
					nr, nc := cur[0]+d[0], cur[1]+d[1]
					if nr < 0 || nc < 0 || nr >= n || nc >= n || grid[nr][nc] != 1 || label[nr][nc] != 0 {
						continue
					}
					label[nr][nc] = id
					stack = append(stack, [2]int{nr, nc})
				}
			}
			sizes = append(sizes, size)
			best = max(best, size)
		}
	}
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if grid[r][c] != 0 {
				continue
			}
			seen := map[int]bool{}
			sum := 1
			for _, d := range dirs {
				nr, nc := r+d[0], c+d[1]
				if nr < 0 || nc < 0 || nr >= n || nc >= n || label[nr][nc] == 0 || seen[label[nr][nc]] {
					continue
				}
				seen[label[nr][nc]] = true
				sum += sizes[label[nr][nc]]
			}
			best = max(best, sum)
		}
	}
	return best
}
