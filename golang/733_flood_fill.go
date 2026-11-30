package leetcode

// LeetCode #733 - Flood Fill
//
// The starting color spreads to the four neighbors, and a matching new color is left untouched.
func floodFill(image [][]int, sr, sc, color int) [][]int {
	start := image[sr][sc]
	if start == color {
		return image
	}
	var paint func(r, c int)
	paint = func(r, c int) {
		if r < 0 || c < 0 || r >= len(image) || c >= len(image[0]) || image[r][c] != start {
			return
		}
		image[r][c] = color
		paint(r+1, c)
		paint(r-1, c)
		paint(r, c+1)
		paint(r, c-1)
	}
	paint(sr, sc)
	return image
}
