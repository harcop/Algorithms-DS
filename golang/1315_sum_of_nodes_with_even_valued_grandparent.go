package leetcode

// LeetCode #1315 - Sum of Nodes with Even-Valued Grandparent
//
// Each node adds its children's values when it is even, because those children are the grandchildren of its parent.
func sumEvenGrandparent(root *TreeNode) int {
	var walk func(*TreeNode, *TreeNode, *TreeNode) int
	walk = func(node, parent, grandparent *TreeNode) int {
		if node == nil {
			return 0
		}
		sum := 0
		if grandparent != nil && grandparent.Val%2 == 0 {
			sum += node.Val
		}
		return sum + walk(node.Left, node, parent) + walk(node.Right, node, parent)
	}
	return walk(root, nil, nil)
}
