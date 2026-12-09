package leetcode

// LeetCode #863 - All Nodes Distance K in Binary Tree
//
// Parents are recorded first, then a search walks k steps through children and parents.
func distanceK(root *TreeNode, target *TreeNode, k int) []int {
	parent := map[*TreeNode]*TreeNode{}
	var link func(*TreeNode)
	link = func(node *TreeNode) {
		if node == nil {
			return
		}
		if node.Left != nil {
			parent[node.Left] = node
		}
		if node.Right != nil {
			parent[node.Right] = node
		}
		link(node.Left)
		link(node.Right)
	}
	link(root)

	seen := map[*TreeNode]bool{target: true}
	queue := []*TreeNode{target}
	for k > 0 && len(queue) > 0 {
		next := make([]*TreeNode, 0, len(queue))
		for _, node := range queue {
			for _, neighbor := range []*TreeNode{node.Left, node.Right, parent[node]} {
				if neighbor == nil || seen[neighbor] {
					continue
				}
				seen[neighbor] = true
				next = append(next, neighbor)
			}
		}
		queue = next
		k--
	}
	out := make([]int, len(queue))
	for i, node := range queue {
		out[i] = node.Val
	}
	return out
}
