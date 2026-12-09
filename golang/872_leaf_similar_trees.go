package leetcode

// LeetCode #872 - Leaf-Similar Trees
//
// The leaf values are collected from left to right, and the two sequences are compared.
func leafSimilar(root1 *TreeNode, root2 *TreeNode) bool {
	first, second := leafValues(root1), leafValues(root2)
	if len(first) != len(second) {
		return false
	}
	for i := range first {
		if first[i] != second[i] {
			return false
		}
	}
	return true
}

func leafValues(root *TreeNode) []int {
	var leaves []int
	var walk func(*TreeNode)
	walk = func(node *TreeNode) {
		if node == nil {
			return
		}
		if node.Left == nil && node.Right == nil {
			leaves = append(leaves, node.Val)
			return
		}
		walk(node.Left)
		walk(node.Right)
	}
	walk(root)
	return leaves
}
