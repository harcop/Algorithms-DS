package leetcode

// LeetCode #907 - Sum of Subarray Minimums
//
// Each value is the minimum on the span to a strictly smaller neighbor on the left and a smaller-or-equal neighbor on the right.
func sumSubarrayMins(arr []int) int {
	const mod = int64(1_000_000_007)
	n := len(arr)
	left := make([]int, n)
	right := make([]int, n)
	stack := make([]int, 0, n)
	for i := 0; i < n; i++ {
		for len(stack) > 0 && arr[stack[len(stack)-1]] > arr[i] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			left[i] = i + 1
		} else {
			left[i] = i - stack[len(stack)-1]
		}
		stack = append(stack, i)
	}
	stack = stack[:0]
	for i := n - 1; i >= 0; i-- {
		for len(stack) > 0 && arr[stack[len(stack)-1]] >= arr[i] {
			stack = stack[:len(stack)-1]
		}
		if len(stack) == 0 {
			right[i] = n - i
		} else {
			right[i] = stack[len(stack)-1] - i
		}
		stack = append(stack, i)
	}
	sum := int64(0)
	for i, value := range arr {
		sum = (sum + int64(value)*int64(left[i])*int64(right[i])) % mod
	}
	return int(sum)
}
