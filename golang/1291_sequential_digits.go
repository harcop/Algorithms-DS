package leetcode

import "sort"

// LeetCode #1291 - Sequential Digits
//
// Every sequential number is built by extending a starting digit, and the values inside the range are sorted.
func sequentialDigits(low int, high int) []int {
	answer := []int{}
	for start := 1; start <= 9; start++ {
		value := 0
		for digit := start; digit <= 9; digit++ {
			value = value*10 + digit
			if value >= low && value <= high {
				answer = append(answer, value)
			}
		}
	}
	sort.Ints(answer)
	return answer
}
