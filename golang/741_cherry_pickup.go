package leetcode

// LeetCode #741 - Cherry Pickup
//
// Two walks move only right or down and share a cherry when they stand on the same cell.
func cherryPickup(grid [][]int) int {
	n := len(grid)
	memo := make([][][]int, n)
	for r := range memo {
		memo[r] = make([][]int, n)
		for c := range memo[r] {
			memo[r][c] = make([]int, n)
			for k := range memo[r][c] {
				memo[r][c][k] = -1
			}
		}
	}
	const blocked = -1 << 29
	var walk func(r1, c1, c2 int) int
	walk = func(r1, c1, c2 int) int {
		r2 := r1 + c1 - c2
		if r1 >= n || c1 >= n || r2 < 0 || r2 >= n || c2 >= n || grid[r1][c1] < 0 || grid[r2][c2] < 0 {
			return blocked
		}
		if r1 == n-1 && c1 == n-1 {
			return grid[r1][c1]
		}
		if memo[r1][c1][c2] != -1 {
			return memo[r1][c1][c2]
		}
		best := blocked
		for _, d1 := range [][2]int{{0, 1}, {1, 0}} {
			for _, d2 := range [][2]int{{0, 1}, {1, 0}} {
				best = max(best, walk(r1+d1[0], c1+d1[1], c2+d2[1]))
			}
		}
		got := blocked
		if best != blocked {
			got = grid[r1][c1] + best
			if r1 != r2 || c1 != c2 {
				got += grid[r2][c2]
			}
		}
		memo[r1][c1][c2] = got
		return got
	}
	if got := walk(0, 0, 0); got > 0 {
		return got
	}
	return 0
}
