package leetcode

import (
	"strconv"
	"strings"
)

// LeetCode #1323 - Maximum 69 Number
//
// Changing the leftmost 6 into a 9 raises the number by the largest possible place value.
func maximum69Number(num int) int {
	digits := []byte(strconv.Itoa(num))
	if i := strings.IndexByte(string(digits), '6'); i >= 0 {
		digits[i] = '9'
	}
	value, _ := strconv.Atoi(string(digits))
	return value
}
