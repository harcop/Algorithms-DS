package leetcode

// LeetCode #869 - Reordered Power of 2
//
// The digit counts of n are compared with the digit counts of every power of two in range.
func reorderedPowerOf2(n int) bool {
	target := powerDigits(n)
	for shift := 0; shift < 31; shift++ {
		if powerDigits(1<<shift) == target {
			return true
		}
	}
	return false
}

func powerDigits(n int) [10]int {
	var count [10]int
	for n > 0 {
		count[n%10]++
		n /= 10
	}
	return count
}
