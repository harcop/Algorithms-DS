package leetcode

// LeetCode #783 - Minimum Distance Between BST Nodes
//
// An inorder walk lists the values in order, so the answer is the smallest gap between neighbors.
func minDiffInBST(root *TreeNode) int {
	best := 1 << 30
	prev := 0
	seen := false
	var walk func(*TreeNode)
	walk = func(node *TreeNode) {
		if node == nil {
			return
		}
		walk(node.Left)
		if seen {
			best = min(best, node.Val-prev)
		}
		seen = true
		prev = node.Val
		walk(node.Right)
	}
	walk(root)
	return best
}
