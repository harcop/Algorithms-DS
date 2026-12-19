package leetcode

// LeetCode #1009 - Complement of Base 10 Integer
//
// Every bit inside the number's width is flipped, and zero becomes one.
func bitwiseComplement(n int) int {
	if n == 0 {
		return 1
	}
	mask := 0
	for value := n; value > 0; value >>= 1 {
		mask = (mask << 1) | 1
	}
	return ^n & mask
}
