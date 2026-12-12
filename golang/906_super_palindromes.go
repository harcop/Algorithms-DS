package leetcode

import "strconv"

// LeetCode #906 - Super Palindromes
//
// Palindromic roots no larger than a billion are squared, and the square counts when it is also a palindrome inside the range.
func superpalindromesInRange(left string, right string) int {
	lo, _ := strconv.ParseInt(left, 10, 64)
	hi, _ := strconv.ParseInt(right, 10, 64)
	count := 0
	mirror := func(s string) string {
		b := []byte(s)
		for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
			b[i], b[j] = b[j], b[i]
		}
		return string(b)
	}
	for seed := 1; seed <= 100000; seed++ {
		text := strconv.Itoa(seed)
		candidates := []string{
			text + mirror(text[:len(text)-1]),
			text + mirror(text),
		}
		for _, candidate := range candidates {
			root, err := strconv.ParseInt(candidate, 10, 64)
			if err != nil || root > 1_000_000_000 {
				continue
			}
			square := root * root
			if square > hi {
				continue
			}
			if square >= lo && isPalindrome(int(square)) {
				count++
			}
		}
	}
	return count
}
