package leetcode

// LeetCode #1120 - Maximum Average Subtree
//
// Each subtree reports its sum and size, and the largest average seen on the way up is kept.
func maximumAverageSubtree(root *TreeNode) float64 {
	best := 0.0
	var walk func(*TreeNode) (int, int)
	walk = func(node *TreeNode) (int, int) {
		if node == nil {
			return 0, 0
		}
		leftSum, leftCount := walk(node.Left)
		rightSum, rightCount := walk(node.Right)
		sum := node.Val + leftSum + rightSum
		count := 1 + leftCount + rightCount
		average := float64(sum) / float64(count)
		if average > best {
			best = average
		}
		return sum, count
	}
	walk(root)
	return best
}
