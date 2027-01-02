package leetcode

// LeetCode #1326 - Minimum Number of Taps to Open to Water a Garden
//
// Each tap becomes a jump from the left end of its range, and the garden is covered like a minimum-jump line.
func minTaps(n int, ranges []int) int {
	reach := make([]int, n+1)
	for i, radius := range ranges {
		left := max(0, i-radius)
		reach[left] = max(reach[left], min(n, i+radius))
	}
	taps, start, end := 0, 0, 0
	for i := 0; i <= n; i++ {
		if i > end {
			return -1
		}
		if i > start {
			start = end
			taps++
		}
		end = max(end, reach[i])
	}
	return taps
}
