package leetcode

// LeetCode #1304 - Find N Unique Integers Sum up to Zero
//
// Positive and negative pairs cancel, and an odd length keeps a zero in the middle.
func sumZero(n int) []int {
	answer := make([]int, n)
	for i := 0; i < n/2; i++ {
		answer[i] = i + 1
		answer[n-1-i] = -(i + 1)
	}
	return answer
}
