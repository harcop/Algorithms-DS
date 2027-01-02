package leetcode

import (
	"strconv"
	"strings"
)

// LeetCode #1317 - Convert Integer to the Sum of Two No-Zero Integers
//
// The first addend walks upward until both it and the remainder contain no zero digit.
func getNoZeroIntegers(n int) []int {
	for first := 1; first < n; first++ {
		second := n - first
		if !strings.Contains(strconv.Itoa(first), "0") && !strings.Contains(strconv.Itoa(second), "0") {
			return []int{first, second}
		}
	}
	return nil
}
