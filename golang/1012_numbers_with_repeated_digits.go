package leetcode

import "strconv"

// LeetCode #1012 - Numbers With Repeated Digits
//
// Numbers with a repeated digit are everything up to n minus the numbers whose digits are all different.
func numDupDigitsAtMostN(n int) int {
	return n - uniqueDigitCount(n)
}

func uniqueDigitCount(n int) int {
	digits := strconv.Itoa(n)
	count := 0
	for length := 1; length < len(digits); length++ {
		count += uniqueNumbersOfLength(length)
	}
	used := [10]bool{}
	for i := 0; i < len(digits); i++ {
		digit := int(digits[i] - '0')
		start := 0
		if i == 0 {
			start = 1
		}
		for candidate := start; candidate < digit; candidate++ {
			if used[candidate] {
				continue
			}
			count += digitPermutations(10-i-1, len(digits)-i-1)
		}
		if used[digit] {
			return count
		}
		used[digit] = true
	}
	return count + 1
}

func uniqueNumbersOfLength(length int) int {
	ways := 9
	available := 9
	for i := 1; i < length; i++ {
		ways *= available
		available--
	}
	return ways
}

func digitPermutations(available int, slots int) int {
	ways := 1
	for i := 0; i < slots; i++ {
		ways *= available
		available--
	}
	return ways
}
