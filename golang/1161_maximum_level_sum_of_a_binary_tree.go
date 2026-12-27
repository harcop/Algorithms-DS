package leetcode

// LeetCode #1161 - Maximum Level Sum of a Binary Tree
//
// Each level is summed in order, and the first level that reaches the largest sum is kept.
func maxLevelSum(root *TreeNode) int {
	queue := []*TreeNode{root}
	bestSum := root.Val
	bestLevel, level := 1, 0
	for len(queue) > 0 {
		level++
		sum := 0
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
		if sum > bestSum {
			bestSum = sum
			bestLevel = level
		}
	}
	return bestLevel
}
