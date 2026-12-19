package leetcode

import "math"

// LeetCode #1008 - Construct Binary Search Tree from Preorder Traversal
//
// The next preorder value becomes a node only while it stays inside the bound set by its ancestors.
func bstFromPreorder(preorder []int) *TreeNode {
	index := 0
	var build func(int) *TreeNode
	build = func(limit int) *TreeNode {
		if index == len(preorder) || preorder[index] > limit {
			return nil
		}
		node := &TreeNode{Val: preorder[index]}
		index++
		node.Left = build(node.Val)
		node.Right = build(limit)
		return node
	}
	return build(math.MaxInt)
}
