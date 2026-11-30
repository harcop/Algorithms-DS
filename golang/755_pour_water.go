package leetcode

// LeetCode #755 - Pour Water
//
// Each drop walks downhill toward the left before it tries the right.
func pourWater(heights []int, volume int, k int) []int {
	for drop := 0; drop < volume; drop++ {
		place := k
		for i := k; i > 0 && heights[i] >= heights[i-1]; i-- {
			if heights[i-1] < heights[place] {
				place = i - 1
			}
		}
		if place == k {
			for i := k; i+1 < len(heights) && heights[i] >= heights[i+1]; i++ {
				if heights[i+1] < heights[place] {
					place = i + 1
				}
			}
		}
		heights[place]++
	}
	return heights
}
