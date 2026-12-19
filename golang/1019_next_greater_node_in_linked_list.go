package leetcode

// LeetCode #1019 - Next Greater Node In Linked List
//
// A decreasing stack of earlier nodes is resolved as soon as a larger value appears.
func nextLargerNodes(head *ListNode) []int {
	values := []int{}
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Val)
	}
	answer := make([]int, len(values))
	stack := []int{}
	for i, value := range values {
		for len(stack) > 0 && values[stack[len(stack)-1]] < value {
			answer[stack[len(stack)-1]] = value
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, i)
	}
	return answer
}
