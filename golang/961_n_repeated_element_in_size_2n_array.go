package leetcode

// LeetCode #961 - N-Repeated Element in Size 2N Array
//
// The value that appears twice is the one repeated n times.
func repeatedNTimes(nums []int) int {
	seen := map[int]bool{}
	for _, value := range nums {
		if seen[value] {
			return value
		}
		seen[value] = true
	}
	return -1
}
