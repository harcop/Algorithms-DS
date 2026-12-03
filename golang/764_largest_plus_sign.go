package leetcode

// LeetCode #764 - Largest Plus Sign
//
// The order at a cell is the shortest run of ones reaching it from the four directions.
func orderOfLargestPlusSign(n int, mines [][]int) int {
	banned := make([][]bool, n)
	arm := make([][]int, n)
	for r := 0; r < n; r++ {
		banned[r] = make([]bool, n)
		arm[r] = make([]int, n)
		for c := 0; c < n; c++ {
			arm[r][c] = n
		}
	}
	for _, mine := range mines {
		banned[mine[0]][mine[1]] = true
	}
	for r := 0; r < n; r++ {
		left, right := 0, 0
		for c := 0; c < n; c++ {
			if banned[r][c] {
				left = 0
			} else {
				left++
			}
			arm[r][c] = min(arm[r][c], left)
			rc := n - 1 - c
			if banned[r][rc] {
				right = 0
			} else {
				right++
			}
			arm[r][rc] = min(arm[r][rc], right)
		}
	}
	for c := 0; c < n; c++ {
		up, down := 0, 0
		for r := 0; r < n; r++ {
			if banned[r][c] {
				up = 0
			} else {
				up++
			}
			arm[r][c] = min(arm[r][c], up)
			rr := n - 1 - r
			if banned[rr][c] {
				down = 0
			} else {
				down++
			}
			arm[rr][c] = min(arm[rr][c], down)
		}
	}
	best := 0
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			best = max(best, arm[r][c])
		}
	}
	return best
}
