package leetcode

// LeetCode #866 - Prime Palindrome
//
// Odd-length palindromes are generated in order, and the first one that is prime and at least n is returned.
func primePalindrome(n int) int {
	if n <= 2 {
		return 2
	}
	if n <= 3 {
		return 3
	}
	if n <= 5 {
		return 5
	}
	if n <= 7 {
		return 7
	}
	if n <= 11 {
		return 11
	}
	for digits := 1; digits <= 5; digits++ {
		start := 1
		for i := 1; i < digits; i++ {
			start *= 10
		}
		for root := start; root < start*10; root++ {
			pal := oddPalindrome(root)
			if pal >= n && isPrimeNumber(pal) {
				return pal
			}
		}
	}
	return -1
}

func oddPalindrome(root int) int {
	pal := root
	root /= 10
	for root > 0 {
		pal = pal*10 + root%10
		root /= 10
	}
	return pal
}

func isPrimeNumber(n int) bool {
	if n < 2 {
		return false
	}
	for divisor := 2; divisor*divisor <= n; divisor++ {
		if n%divisor == 0 {
			return false
		}
	}
	return true
}
