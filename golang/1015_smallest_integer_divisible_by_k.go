package leetcode

// LeetCode #1015 - Smallest Integer Divisible by K
//
// A number made of ones is built by remainder, and a multiple of 2 or 5 can never divide such a number.
func smallestRepunitDivByK(k int) int {
	if k%2 == 0 || k%5 == 0 {
		return -1
	}
	remainder := 0
	for length := 1; length <= k; length++ {
		remainder = (remainder*10 + 1) % k
		if remainder == 0 {
			return length
		}
	}
	return -1
}
