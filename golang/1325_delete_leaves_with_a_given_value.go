package leetcode

// LeetCode #1325 - Delete Leaves With a Given Value
//
// Children are cleaned first, and a node that becomes a matching leaf is removed as well.
func removeLeafNodes(root *TreeNode, target int) *TreeNode {
	if root == nil {
		return nil
	}
	root.Left = removeLeafNodes(root.Left, target)
	root.Right = removeLeafNodes(root.Right, target)
	if root.Left == nil && root.Right == nil && root.Val == target {
		return nil
	}
	return root
}
