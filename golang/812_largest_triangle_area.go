package leetcode

// LeetCode #812 - Largest Triangle Area
//
// Every triple of points is measured with the shoelace formula, and the largest area is kept.
func largestTriangleArea(points [][]int) float64 {
	best := 0.0
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			for k := j + 1; k < len(points); k++ {
				best = max(best, triangleArea(points[i], points[j], points[k]))
			}
		}
	}
	return best
}

func triangleArea(a, b, c []int) float64 {
	area := int64(a[0])*(int64(b[1])-int64(c[1])) +
		int64(b[0])*(int64(c[1])-int64(a[1])) +
		int64(c[0])*(int64(a[1])-int64(b[1]))
	if area < 0 {
		area = -area
	}
	return float64(area) / 2
}
