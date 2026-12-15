package leetcode

// LeetCode #956 - Tallest Billboard
//
// Each rod joins the left support, the right support, or neither, and equal heights keep the taller left side.
func tallestBillboard(rods []int) int {
	total := 0
	for _, rod := range rods {
		total += rod
	}
	offset := total
	height := make([]int, 2*total+1)
	for i := range height {
		height[i] = -1
	}
	height[offset] = 0
	for _, rod := range rods {
		next := append([]int(nil), height...)
		for diff := 0; diff < len(height); diff++ {
			if height[diff] < 0 {
				continue
			}
			if diff+rod < len(next) {
				next[diff+rod] = max(next[diff+rod], height[diff]+rod)
			}
			if diff-rod >= 0 {
				next[diff-rod] = max(next[diff-rod], height[diff])
			}
		}
		height = next
	}
	return max(0, height[offset])
}
