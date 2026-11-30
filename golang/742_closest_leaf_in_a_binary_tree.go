package leetcode

// LeetCode #742 - Closest Leaf in a Binary Tree
//
// The closest leaf is the first leaf met by walking through children and parents.
func findClosestLeaf(root *TreeNode, k int) int {
	parent := map[*TreeNode]*TreeNode{}
	var target *TreeNode
	var walk func(*TreeNode)
	walk = func(node *TreeNode) {
		if node == nil {
			return
		}
		if node.Val == k {
			target = node
		}
		if node.Left != nil {
			parent[node.Left] = node
			walk(node.Left)
		}
		if node.Right != nil {
			parent[node.Right] = node
			walk(node.Right)
		}
	}
	walk(root)

	queue := []*TreeNode{target}
	seen := map[*TreeNode]bool{target: true}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if node.Left == nil && node.Right == nil {
			return node.Val
		}
		for _, next := range []*TreeNode{node.Left, node.Right, parent[node]} {
			if next != nil && !seen[next] {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}
	return target.Val
}
