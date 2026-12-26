package leetcode

// LeetCode #1145 - Binary Tree Coloring Game
//
// After the first player takes x, the second player wins by owning the largest of the left subtree, right subtree, and parent side.
func btreeGameWinningMove(root *TreeNode, n int, x int) bool {
	var find func(*TreeNode) *TreeNode
	find = func(node *TreeNode) *TreeNode {
		if node == nil || node.Val == x {
			return node
		}
		if found := find(node.Left); found != nil {
			return found
		}
		return find(node.Right)
	}
	var count func(*TreeNode) int
	count = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		return 1 + count(node.Left) + count(node.Right)
	}
	chosen := find(root)
	left, right := count(chosen.Left), count(chosen.Right)
	parent := n - left - right - 1
	best := left
	if right > best {
		best = right
	}
	if parent > best {
		best = parent
	}
	return best > n/2
}
