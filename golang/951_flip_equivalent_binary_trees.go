package leetcode

// LeetCode #951 - Flip Equivalent Binary Trees
//
// Equal roots match when their children match in order or with the two sides swapped.
func flipEquiv(root1 *TreeNode, root2 *TreeNode) bool {
	if root1 == nil || root2 == nil {
		return root1 == root2
	}
	if root1.Val != root2.Val {
		return false
	}
	same := flipEquiv(root1.Left, root2.Left) && flipEquiv(root1.Right, root2.Right)
	flipped := flipEquiv(root1.Left, root2.Right) && flipEquiv(root1.Right, root2.Left)
	return same || flipped
}
