package leetcode

// LeetCode #1038 - Binary Search Tree to Greater Sum Tree
//
// Larger keys are visited first, and each node becomes its own value plus every key already seen.
func bstToGst(root *TreeNode) *TreeNode {
	sum := 0
	var walk func(*TreeNode)
	walk = func(node *TreeNode) {
		if node == nil {
			return
		}
		walk(node.Right)
		sum += node.Val
		node.Val = sum
		walk(node.Left)
	}
	walk(root)
	return root
}
