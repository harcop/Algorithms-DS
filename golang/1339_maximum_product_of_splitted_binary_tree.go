package leetcode

// LeetCode #1339 - Maximum Product of Splitted Binary Tree
//
// LeetCode names this maxProduct; that name already belongs to a maximum product subarray (#152).
// Every subtree sum is paired with the remaining tree sum, and the largest product is reduced modulo 1e9+7.
func maxProductSplitted(root *TreeNode) int {
	const mod = 1_000_000_007
	var total int
	var sum func(*TreeNode) int
	sum = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		return node.Val + sum(node.Left) + sum(node.Right)
	}
	total = sum(root)
	best := 0
	var walk func(*TreeNode) int
	walk = func(node *TreeNode) int {
		if node == nil {
			return 0
		}
		subtree := node.Val + walk(node.Left) + walk(node.Right)
		best = max(best, subtree*(total-subtree))
		return subtree
	}
	walk(root)
	return best % mod
}
