package leetcode

// LeetCode #865 - Smallest Subtree with all the Deepest Nodes
//
// The answer is the deepest node whose left and right subtrees reach equally far.
func subtreeWithAllDeepest(root *TreeNode) *TreeNode {
	node, _ := deepestSubtree(root)
	return node
}

func deepestSubtree(node *TreeNode) (*TreeNode, int) {
	if node == nil {
		return nil, 0
	}
	left, leftDepth := deepestSubtree(node.Left)
	right, rightDepth := deepestSubtree(node.Right)
	if leftDepth == rightDepth {
		return node, leftDepth + 1
	}
	if leftDepth > rightDepth {
		return left, leftDepth + 1
	}
	return right, rightDepth + 1
}
