package leetcode

// LeetCode #776 - Split BST
//
// Values no larger than the target stay in the first tree, and the cut follows the search path.
func splitBST(root *TreeNode, target int) []*TreeNode {
	if root == nil {
		return []*TreeNode{nil, nil}
	}
	if root.Val <= target {
		parts := splitBST(root.Right, target)
		root.Right = parts[0]
		return []*TreeNode{root, parts[1]}
	}
	parts := splitBST(root.Left, target)
	root.Left = parts[1]
	return []*TreeNode{parts[0], root}
}
