package leetcode

// LeetCode #897 - Increasing Order Search Tree
//
// An inorder walk relinks every node as the right child of the previous one.
func increasingBST(root *TreeNode) *TreeNode {
	dummy := &TreeNode{}
	tail := dummy
	var walk func(*TreeNode)
	walk = func(node *TreeNode) {
		if node == nil {
			return
		}
		walk(node.Left)
		node.Left = nil
		tail.Right = node
		tail = node
		walk(node.Right)
	}
	walk(root)
	return dummy.Right
}
