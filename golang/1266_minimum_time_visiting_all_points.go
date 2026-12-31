package leetcode

// LeetCode #1266 - Minimum Time Visiting All Points
//
// Each hop takes as many seconds as the larger of the horizontal and vertical gaps, because diagonal steps cover both.
func minTimeToVisitAllPoints(points [][]int) int {
	seconds := 0
	for i := 1; i < len(points); i++ {
		dx := absInt(points[i][0] - points[i-1][0])
		dy := absInt(points[i][1] - points[i-1][1])
		seconds += max(dx, dy)
	}
	return seconds
}
