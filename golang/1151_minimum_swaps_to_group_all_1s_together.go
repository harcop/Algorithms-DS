package leetcode

// LeetCode #1151 - Minimum Swaps to Group All 1's Together
//
// All ones must fill some window of their own count, and the zeros inside the densest such window are the swaps.
func minSwaps(data []int) int {
	ones := 0
	for _, value := range data {
		ones += value
	}
	window := 0
	for i := 0; i < ones; i++ {
		window += data[i]
	}
	best := window
	for i := ones; i < len(data); i++ {
		window += data[i] - data[i-ones]
		if window > best {
			best = window
		}
	}
	return ones - best
}
