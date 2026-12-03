package leetcode

// LeetCode #775 - Global and Local Inversions
//
// Every local inversion is already global, so the counts match when no value sits more than one place from its index.
func isIdealPermutation(nums []int) bool {
	for i, value := range nums {
		if value-i > 1 || i-value > 1 {
			return false
		}
	}
	return true
}
