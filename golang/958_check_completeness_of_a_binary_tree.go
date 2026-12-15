package leetcode

// LeetCode #958 - Check Completeness of a Binary Tree
//
// Level order may see one missing child, and every node after that missing child must be absent.
func isCompleteTree(root *TreeNode) bool {
	queue := []*TreeNode{root}
	missing := false
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if node == nil {
			missing = true
			continue
		}
		if missing {
			return false
		}
		queue = append(queue, node.Left, node.Right)
	}
	return true
}
