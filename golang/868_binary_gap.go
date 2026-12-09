package leetcode

// LeetCode #868 - Binary Gap
//
// The distance between consecutive one-bits is measured, and the widest gap is kept.
func binaryGap(n int) int {
	best, last := 0, -1
	for bit := 0; n > 0; bit++ {
		if n&1 == 1 {
			if last >= 0 {
				best = max(best, bit-last)
			}
			last = bit
		}
		n >>= 1
	}
	return best
}
