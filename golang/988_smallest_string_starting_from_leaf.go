package leetcode

// LeetCode #988 - Smallest String Starting From Leaf
//
// Each root-to-leaf path is read from the leaf upward, and the lexicographically smallest one is kept.
func smallestFromLeaf(root *TreeNode) string {
	best := ""
	var walk func(*TreeNode, string)
	walk = func(node *TreeNode, path string) {
		if node == nil {
			return
		}
		path = string(byte('a'+node.Val)) + path
		if node.Left == nil && node.Right == nil && (best == "" || path < best) {
			best = path
		}
		walk(node.Left, path)
		walk(node.Right, path)
	}
	walk(root, "")
	return best
}
