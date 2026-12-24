package leetcode

// LeetCode #1110 - Delete Nodes And Return Forest
//
// Children are rewritten first, and a kept node whose parent was deleted becomes a new forest root.
func delNodes(root *TreeNode, toDelete []int) []*TreeNode {
	remove := map[int]bool{}
	for _, value := range toDelete {
		remove[value] = true
	}
	forest := []*TreeNode{}
	var walk func(*TreeNode, bool) *TreeNode
	walk = func(node *TreeNode, parentDeleted bool) *TreeNode {
		if node == nil {
			return nil
		}
		deleted := remove[node.Val]
		if parentDeleted && !deleted {
			forest = append(forest, node)
		}
		node.Left = walk(node.Left, deleted)
		node.Right = walk(node.Right, deleted)
		if deleted {
			return nil
		}
		return node
	}
	walk(root, true)
	return forest
}
