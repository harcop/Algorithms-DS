package leetcode

// LeetCode #829 - Consecutive Numbers Sum
//
// N is a run of k positive integers when the leftover after the triangular offset divides k.
func consecutiveNumbersSum(n int) int {
	count := 0
	target := int64(n)
	for k := int64(1); k*(k-1)/2 < target; k++ {
		if (target-k*(k-1)/2)%k == 0 {
			count++
		}
	}
	return count
}
