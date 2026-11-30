package leetcode

import "strconv"

// LeetCode #738 - Monotone Increasing Digits
//
// The first descent is lowered, and every digit after that becomes 9.
func monotoneIncreasingDigits(n int) int {
	digits := []byte(strconv.Itoa(n))
	mark := len(digits)
	for i := len(digits) - 1; i > 0; i-- {
		if digits[i] < digits[i-1] {
			digits[i-1]--
			mark = i
		}
	}
	for i := mark; i < len(digits); i++ {
		digits[i] = '9'
	}
	value, _ := strconv.Atoi(string(digits))
	return value
}
