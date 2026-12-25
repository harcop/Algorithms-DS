package leetcode

// LeetCode #1137 - N-th Tribonacci Number
//
// The last three terms are kept, and each new term is their sum.
func tribonacci(n int) int {
	first, second, third := 0, 1, 1
	for i := 0; i < n; i++ {
		first, second, third = second, third, first+second+third
	}
	return first
}
