package leetcode

// LeetCode #978 - Longest Turbulent Subarray
//
// A rise continues a fall, a fall continues a rise, and an equal pair starts over.
func maxTurbulenceSize(arr []int) int {
	best, rise, fall := 1, 1, 1
	for i := 1; i < len(arr); i++ {
		switch {
		case arr[i] > arr[i-1]:
			rise = fall + 1
			fall = 1
		case arr[i] < arr[i-1]:
			fall = rise + 1
			rise = 1
		default:
			rise, fall = 1, 1
		}
		best = max(best, max(rise, fall))
	}
	return best
}
