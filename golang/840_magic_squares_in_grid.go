package leetcode

// LeetCode #840 - Magic Squares In Grid
//
// A 3 by 3 square is magic when it holds 1 through 9 once and every line sums to the same total.
func numMagicSquaresInside(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	count := 0
	for r := 0; r+2 < rows; r++ {
		for c := 0; c+2 < cols; c++ {
			if magicSquare(grid, r, c) {
				count++
			}
		}
	}
	return count
}

func magicSquare(grid [][]int, r, c int) bool {
	var seen [10]bool
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			value := grid[r+i][c+j]
			if value < 1 || value > 9 || seen[value] {
				return false
			}
			seen[value] = true
		}
	}
	sum := grid[r][c] + grid[r][c+1] + grid[r][c+2]
	for i := 0; i < 3; i++ {
		if grid[r+i][c]+grid[r+i][c+1]+grid[r+i][c+2] != sum {
			return false
		}
		if grid[r][c+i]+grid[r+1][c+i]+grid[r+2][c+i] != sum {
			return false
		}
	}
	if grid[r][c]+grid[r+1][c+1]+grid[r+2][c+2] != sum {
		return false
	}
	return grid[r][c+2]+grid[r+1][c+1]+grid[r+2][c] == sum
}
