package leetcode

// LeetCode #1232 - Check If It Is a Straight Line
//
// Every later point must keep the same slope as the first two points, checked with a cross product.
func checkStraightLine(coordinates [][]int) bool {
	x0, y0 := coordinates[0][0], coordinates[0][1]
	x1, y1 := coordinates[1][0], coordinates[1][1]
	for i := 2; i < len(coordinates); i++ {
		x, y := coordinates[i][0], coordinates[i][1]
		if (x1-x0)*(y-y0) != (x-x0)*(y1-y0) {
			return false
		}
	}
	return true
}
