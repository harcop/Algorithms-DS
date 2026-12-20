package leetcode

// LeetCode #1026 - Maximum Difference Between Node and Ancestor
//
// Each path keeps its lowest and highest ancestor, and the node is compared with both.
func maxAncestorDiff(root *TreeNode) int {
	best := 0
	var walk func(*TreeNode, int, int)
	walk = func(node *TreeNode, low int, high int) {
		if node == nil {
			return
		}
		best = max(best, absInt(node.Val-low), absInt(node.Val-high))
		walk(node.Left, min(low, node.Val), max(high, node.Val))
		walk(node.Right, min(low, node.Val), max(high, node.Val))
	}
	walk(root, root.Val, root.Val)
	return best
}
