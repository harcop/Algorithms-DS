package leetcode

// LeetCode #1238 - Circular Permutation in Binary Representation
//
// A Gray code already changes one bit at a time, and XOR with start rotates that cycle onto the required first value.
func circularPermutation(n int, start int) []int {
	size := 1 << n
	answer := make([]int, size)
	for i := 0; i < size; i++ {
		answer[i] = start ^ i ^ (i >> 1)
	}
	return answer
}
