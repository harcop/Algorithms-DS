package leetcode

// LeetCode #1022 - Sum of Root To Leaf Binary Numbers
//
// Each path shifts the value so far and adds the node, and a leaf contributes the finished number.
func sumRootToLeaf(root *TreeNode) int {
	var walk func(*TreeNode, int) int
	walk = func(node *TreeNode, value int) int {
		if node == nil {
			return 0
		}
		value = value*2 + node.Val
		if node.Left == nil && node.Right == nil {
			return value
		}
		return walk(node.Left, value) + walk(node.Right, value)
	}
	return walk(root, 0)
}
