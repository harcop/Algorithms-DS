package leetcode

// LeetCode #793 - Preimage Size of Factorial Zeroes Function
//
// LeetCode's trailing-zero count is trailingZeroes; that name belongs to #172.
// The count stays fixed for five consecutive integers, or it skips a value.
func preimageSizeFZF(k int) int {
	lo, hi := 0, 5*k+5
	for lo < hi {
		mid := lo + (hi-lo)/2
		if factorialZeros(mid) < k {
			lo = mid + 1
			continue
		}
		hi = mid
	}
	if factorialZeros(lo) == k {
		return 5
	}
	return 0
}

func factorialZeros(n int) int {
	zeros := 0
	for n > 0 {
		n /= 5
		zeros += n
	}
	return zeros
}
