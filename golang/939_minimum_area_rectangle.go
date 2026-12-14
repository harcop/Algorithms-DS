package leetcode

// LeetCode #939 - Minimum Area Rectangle
//
// Two opposite corners define a rectangle when the other two corners are also present.
func minAreaRect(points [][]int) int {
	seen := make(map[[2]int]bool, len(points))
	for _, point := range points {
		seen[[2]int{point[0], point[1]}] = true
	}
	best := 0
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			x1, y1 := points[i][0], points[i][1]
			x2, y2 := points[j][0], points[j][1]
			if x1 == x2 || y1 == y2 {
				continue
			}
			if !seen[[2]int{x1, y2}] || !seen[[2]int{x2, y1}] {
				continue
			}
			area := absInt(x2-x1) * absInt(y2-y1)
			if best == 0 || area < best {
				best = area
			}
		}
	}
	return best
}
