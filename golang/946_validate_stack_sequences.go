package leetcode

// LeetCode #946 - Validate Stack Sequences
//
// Values are pushed in order, and the stack top is popped whenever it is the next wanted value.
func validateStackSequences(pushed []int, popped []int) bool {
	stack := make([]int, 0, len(pushed))
	next := 0
	for _, value := range pushed {
		stack = append(stack, value)
		for len(stack) > 0 && next < len(popped) && stack[len(stack)-1] == popped[next] {
			stack = stack[:len(stack)-1]
			next++
		}
	}
	return next == len(popped)
}
