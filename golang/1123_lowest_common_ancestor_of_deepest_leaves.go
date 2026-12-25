package leetcode

// LeetCode #1123 - Lowest Common Ancestor of Deepest Leaves
//
// Each subtree reports its deepest ancestor and depth, and the current node wins when both sides reach equally far.
func lcaDeepestLeaves(root *TreeNode) *TreeNode {
	node, _ := deepestLeavesLCA(root)
	return node
}

func deepestLeavesLCA(node *TreeNode) (*TreeNode, int) {
	if node == nil {
		return nil, 0
	}
	left, leftDepth := deepestLeavesLCA(node.Left)
	right, rightDepth := deepestLeavesLCA(node.Right)
	if leftDepth > rightDepth {
		return left, leftDepth + 1
	}
	if rightDepth > leftDepth {
		return right, rightDepth + 1
	}
	return node, leftDepth + 1
}
