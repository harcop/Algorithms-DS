package leetcode

// LeetCode #1284 - Minimum Number of Flips to Convert Binary Matrix to Zero Matrix
//
// Each matrix is packed into bits, and breadth-first search tries every cell flip until the zero matrix appears.
func minFlips(mat [][]int) int {
	rows, cols := len(mat), len(mat[0])
	start := 0
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if mat[row][col] == 1 {
				start |= 1 << (row*cols + col)
			}
		}
	}
	if start == 0 {
		return 0
	}
	seen := map[int]bool{start: true}
	queue := []int{start}
	steps := 0
	dirs := [5][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		steps++
		for size := len(queue); size > 0; size-- {
			state := queue[0]
			queue = queue[1:]
			for row := 0; row < rows; row++ {
				for col := 0; col < cols; col++ {
					next := state
					for _, step := range dirs {
						nr, nc := row+step[0], col+step[1]
						if nr < 0 || nc < 0 || nr >= rows || nc >= cols {
							continue
						}
						next ^= 1 << (nr*cols + nc)
					}
					if next == 0 {
						return steps
					}
					if seen[next] {
						continue
					}
					seen[next] = true
					queue = append(queue, next)
				}
			}
		}
	}
	return -1
}
