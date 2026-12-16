package leetcode

import "math"

// LeetCode #963 - Minimum Area Rectangle II
//
// Segments that share a midpoint and a length are the diagonals of a rectangle.
func minAreaFreeRect(points [][]int) float64 {
	type diagonal struct {
		cx, cy, length int
	}
	groups := map[diagonal][][2]int{}
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			dx := points[i][0] - points[j][0]
			dy := points[i][1] - points[j][1]
			key := diagonal{
				cx:     points[i][0] + points[j][0],
				cy:     points[i][1] + points[j][1],
				length: dx*dx + dy*dy,
			}
			groups[key] = append(groups[key], [2]int{i, j})
		}
	}
	best := 0.0
	for _, pairs := range groups {
		for a := 0; a < len(pairs); a++ {
			for b := a + 1; b < len(pairs); b++ {
				origin := points[pairs[a][0]]
				side := 1.0
				for _, end := range pairs[b] {
					dx := float64(origin[0] - points[end][0])
					dy := float64(origin[1] - points[end][1])
					side *= math.Hypot(dx, dy)
				}
				if best == 0 || side < best {
					best = side
				}
			}
		}
	}
	return best
}
