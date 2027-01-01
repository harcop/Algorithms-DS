package leetcode

// LeetCode #1283 - Find the Smallest Divisor Given a Threshold
//
// Divisors are searched from small to large, and a candidate is kept when the rounded-up quotients stay within the threshold.
func smallestDivisor(nums []int, threshold int) int {
	low, high := 1, 1
	for _, value := range nums {
		if value > high {
			high = value
		}
	}
	for low < high {
		mid := (low + high) / 2
		sum := 0
		for _, value := range nums {
			sum += (value + mid - 1) / mid
		}
		if sum <= threshold {
			high = mid
			continue
		}
		low = mid + 1
	}
	return low
}
