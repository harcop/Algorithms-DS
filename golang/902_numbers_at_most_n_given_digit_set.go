package leetcode

import "strconv"

// LeetCode #902 - Numbers At Most N Given Digit Set
//
// Shorter numbers use every sequence of the allowed digits, then same-length numbers are counted until a digit passes n.
func atMostNGivenDigitSet(digits []string, n int) int {
	limit := strconv.Itoa(n)
	places := len(limit)
	choices := len(digits)
	pow := func(exp int) int {
		result := 1
		for i := 0; i < exp; i++ {
			result *= choices
		}
		return result
	}
	count := 0
	for length := 1; length < places; length++ {
		count += pow(length)
	}
	for i := 0; i < places; i++ {
		matched := false
		for _, digit := range digits {
			if digit[0] < limit[i] {
				count += pow(places - 1 - i)
			} else if digit[0] == limit[i] {
				matched = true
				break
			}
		}
		if !matched {
			return count
		}
	}
	return count + 1
}
