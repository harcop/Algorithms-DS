package leetcode

// LeetCode #836 - Rectangle Overlap
//
// The rectangles overlap when each one starts before the other ends, on both axes.
func isRectangleOverlap(rec1 []int, rec2 []int) bool {
	return rec1[0] < rec2[2] && rec2[0] < rec1[2] && rec1[1] < rec2[3] && rec2[1] < rec1[3]
}
