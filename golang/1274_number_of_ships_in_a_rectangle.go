package leetcode

// Sea reports whether a rectangle contains at least one ship.
type Sea interface {
	HasShips(topRight, bottomLeft []int) bool
}

// LeetCode #1274 - Number of Ships in a Rectangle
//
// Empty rectangles are discarded, a single occupied cell counts as one ship, and every larger occupied rectangle is split into four.
func countShips(sea Sea, topRight, bottomLeft []int) int {
	x1, y1 := bottomLeft[0], bottomLeft[1]
	x2, y2 := topRight[0], topRight[1]
	if x1 > x2 || y1 > y2 || !sea.HasShips(topRight, bottomLeft) {
		return 0
	}
	if x1 == x2 && y1 == y2 {
		return 1
	}
	midX, midY := (x1+x2)/2, (y1+y2)/2
	return countShips(sea, []int{midX, midY}, []int{x1, y1}) +
		countShips(sea, []int{x2, midY}, []int{midX + 1, y1}) +
		countShips(sea, []int{midX, y2}, []int{x1, midY + 1}) +
		countShips(sea, topRight, []int{midX + 1, midY + 1})
}
