package leetcode

// LeetCode #1302 - Deepest Leaves Sum
//
// Each level replaces the running sum, so the last completed level is the deepest leaves total.
func deepestLeavesSum(root *TreeNode) int {
	if root == nil {
		return 0
	}
	queue := []*TreeNode{root}
	sum := 0
	for len(queue) > 0 {
		sum = 0
		for size := len(queue); size > 0; size-- {
			node := queue[0]
			queue = queue[1:]
			sum += node.Val
			if node.Left != nil {
				queue = append(queue, node.Left)
			}
			if node.Right != nil {
				queue = append(queue, node.Right)
			}
		}
	}
	return sum
}
