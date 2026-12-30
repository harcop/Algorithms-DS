package leetcode

// LeetCode #1240 - Tiling a Rectangle with the Fewest Squares
//
// The lowest open row is filled with the largest square that fits, and the search keeps the fewest squares that cover the rectangle.
func tilingRectangle(n int, m int) int {
	if n > m {
		n, m = m, n
	}
	height := make([]int, n)
	best := n * m
	var fill func(int)
	fill = func(used int) {
		if used >= best {
			return
		}
		lowest, start := m, -1
		for i := 0; i < n; i++ {
			if height[i] < lowest {
				lowest = height[i]
				start = i
			}
		}
		if lowest == m {
			best = used
			return
		}
		end := start
		for end < n && height[end] == lowest && end-start+1 <= m-lowest {
			end++
		}
		for size := end - start; size >= 1; size-- {
			for i := start; i < start+size; i++ {
				height[i] += size
			}
			fill(used + 1)
			for i := start; i < start+size; i++ {
				height[i] -= size
			}
		}
	}
	fill(0)
	return best
}
