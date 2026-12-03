package leetcode

import "math/bits"

// LeetCode #762 - Prime Number of Set Bits in Binary Representation
//
// A number counts when the number of 1 bits in it is a prime.
func countPrimeSetBits(left, right int) int {
	prime := [32]bool{}
	for _, p := range []int{2, 3, 5, 7, 11, 13, 17, 19} {
		prime[p] = true
	}
	total := 0
	for n := left; n <= right; n++ {
		if prime[bits.OnesCount(uint(n))] {
			total++
		}
	}
	return total
}
