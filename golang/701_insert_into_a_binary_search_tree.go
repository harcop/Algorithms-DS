package leetcode

// LeetCode #701 - Insert into a Binary Search Tree
//
// A missing child is the place for the new value, on the left when it is smaller and on the right when it is larger.
func insertIntoBST(root *TreeNode, val int) *TreeNode {
	if root == nil {
		return &TreeNode{Val: val}
	}
	if val < root.Val {
		root.Left = insertIntoBST(root.Left, val)
		return root
	}
	root.Right = insertIntoBST(root.Right, val)
	return root
}
