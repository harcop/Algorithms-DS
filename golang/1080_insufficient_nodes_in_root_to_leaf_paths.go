package leetcode

// LeetCode #1080 - Insufficient Nodes in Root to Leaf Paths
//
// A node is dropped when every remaining path from it to a leaf falls short of the leftover limit.
func sufficientSubset(root *TreeNode, limit int) *TreeNode {
	if root == nil {
		return nil
	}
	if root.Left == nil && root.Right == nil {
		if root.Val < limit {
			return nil
		}
		return root
	}
	root.Left = sufficientSubset(root.Left, limit-root.Val)
	root.Right = sufficientSubset(root.Right, limit-root.Val)
	if root.Left == nil && root.Right == nil {
		return nil
	}
	return root
}
