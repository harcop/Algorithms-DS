package leetcode

// LeetCode #1047 - Remove All Adjacent Duplicates In String
//
// A letter cancels the previous one when they match, and otherwise it stays on the stack.
func removeAdjacentDuplicates(s string) string {
	stack := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if len(stack) > 0 && stack[len(stack)-1] == s[i] {
			stack = stack[:len(stack)-1]
			continue
		}
		stack = append(stack, s[i])
	}
	return string(stack)
}
