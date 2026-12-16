package leetcode

// LeetCode #971 - Flip Binary Tree To Match Preorder Traversal
//
// A node is flipped when its left child is not the next voyage value, and the walk fails if the value still does not match.
func flipMatchVoyage(root *TreeNode, voyage []int) []int {
	flips := make([]int, 0)
	index := 0
	var walk func(*TreeNode) bool
	walk = func(node *TreeNode) bool {
		if node == nil {
			return true
		}
		if index >= len(voyage) || node.Val != voyage[index] {
			return false
		}
		index++
		if node.Left != nil && index < len(voyage) && node.Left.Val != voyage[index] {
			flips = append(flips, node.Val)
			return walk(node.Right) && walk(node.Left)
		}
		return walk(node.Left) && walk(node.Right)
	}
	if !walk(root) {
		return []int{-1}
	}
	return flips
}
