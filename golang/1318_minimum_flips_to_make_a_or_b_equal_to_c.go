package leetcode

// LeetCode #1318 - Minimum Flips to Make a OR b Equal to c
//
// LeetCode names this minFlips; that name already belongs to a binary-matrix flip search (#1284).
// A required 1 bit needs one of a or b set, and a required 0 bit clears every 1 in a and b.
func minFlipsOrEqual(a int, b int, c int) int {
	flips := 0
	for a > 0 || b > 0 || c > 0 {
		abit, bbit, cbit := a&1, b&1, c&1
		if cbit == 1 {
			if abit|bbit == 0 {
				flips++
			}
		} else {
			flips += abit + bbit
		}
		a >>= 1
		b >>= 1
		c >>= 1
	}
	return flips
}
