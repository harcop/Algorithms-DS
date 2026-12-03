package leetcode

// LeetCode #778 - Swim in Rising Water
//
// Binary search the time, and a cell is usable once the water is at least as high as it is.
func swimInWater(grid [][]int) int {
	n := len(grid)
	lo, hi := grid[0][0], n*n-1
	for lo < hi {
		mid := (lo + hi) / 2
		if canSwim(grid, mid) {
			hi = mid
			continue
		}
		lo = mid + 1
	}
	return lo
}

func canSwim(grid [][]int, t int) bool {
	n := len(grid)
	if grid[0][0] > t {
		return false
	}
	seen := make([][]bool, n)
	for r := range seen {
		seen[r] = make([]bool, n)
	}
	seen[0][0] = true
	queue := [][2]int{{0, 0}}
	dirs := [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur[0] == n-1 && cur[1] == n-1 {
			return true
		}
		for _, d := range dirs {
			r, c := cur[0]+d[0], cur[1]+d[1]
			if r < 0 || c < 0 || r >= n || c >= n || seen[r][c] || grid[r][c] > t {
				continue
			}
			seen[r][c] = true
			queue = append(queue, [2]int{r, c})
		}
	}
	return false
}
