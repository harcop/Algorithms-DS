package leetcode

// LeetCode #1028 - Recover a Tree From Preorder Traversal
//
// The dash count is the depth, and the parent is the most recent node one level above.
func recoverFromPreorder(traversal string) *TreeNode {
	stack := []*TreeNode{}
	i := 0
	for i < len(traversal) {
		depth := 0
		for i < len(traversal) && traversal[i] == '-' {
			depth++
			i++
		}
		value := 0
		for i < len(traversal) && traversal[i] != '-' {
			value = value*10 + int(traversal[i]-'0')
			i++
		}
		node := &TreeNode{Val: value}
		for len(stack) > depth {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 {
			parent := stack[len(stack)-1]
			if parent.Left == nil {
				parent.Left = node
			} else {
				parent.Right = node
			}
		}
		stack = append(stack, node)
	}
	return stack[0]
}
