package leetcode

// LeetCode #979 - Distribute Coins in Binary Tree
//
// Each subtree reports how many coins it must send or receive, and every coin moved across an edge counts once.
func distributeCoins(root *TreeNode) int {
	moves := 0
	var balance func(*TreeNode) int
	balance = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		left := balance(node.Left)
		right := balance(node.Right)
		moves += absInt(left) + absInt(right)
		return node.Val + left + right - 1
	}
	balance(root)
	return moves
}
