package leetcode

// LeetCode #1231 - Divide Chocolate
//
// A binary search finds the largest piece sweetness that still lets the bar split into k + 1 contiguous pieces.
func maximizeSweetness(sweetness []int, k int) int {
	low, high := 1, 0
	for _, value := range sweetness {
		high += value
	}
	high /= k + 1
	canSplit := func(limit int) bool {
		pieces, sum := 0, 0
		for _, value := range sweetness {
			sum += value
			if sum >= limit {
				pieces++
				sum = 0
			}
		}
		return pieces >= k+1
	}
	for low < high {
		mid := (low + high + 1) / 2
		if canSplit(mid) {
			low = mid
			continue
		}
		high = mid - 1
	}
	return low
}
