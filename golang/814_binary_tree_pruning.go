package leetcode

// LeetCode #814 - Binary Tree Pruning
//
// A node stays only when it is a 1 or one of its children still holds a 1.
func pruneTree(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	root.Left = pruneTree(root.Left)
	root.Right = pruneTree(root.Right)
	if root.Left == nil && root.Right == nil && root.Val == 0 {
		return nil
	}
	return root
}
