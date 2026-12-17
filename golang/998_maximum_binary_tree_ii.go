package leetcode

// LeetCode #998 - Maximum Binary Tree II
//
// The new value walks down the right spine until it is larger than the node there, then takes that node's place.
func insertIntoMaxTree(root *TreeNode, val int) *TreeNode {
	if root == nil || root.Val < val {
		return &TreeNode{Val: val, Left: root}
	}
	root.Right = insertIntoMaxTree(root.Right, val)
	return root
}
