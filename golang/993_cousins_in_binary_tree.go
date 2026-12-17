package leetcode

// LeetCode #993 - Cousins in Binary Tree
//
// The two values are cousins when they sit at the same depth under different parents.
func isCousins(root *TreeNode, x int, y int) bool {
	type place struct {
		parent *TreeNode
		depth  int
	}
	found := map[int]place{}
	var walk func(*TreeNode, *TreeNode, int)
	walk = func(node, parent *TreeNode, depth int) {
		if node == nil {
			return
		}
		if node.Val == x || node.Val == y {
			found[node.Val] = place{parent: parent, depth: depth}
		}
		walk(node.Left, node, depth+1)
		walk(node.Right, node, depth+1)
	}
	walk(root, nil, 0)
	return found[x].depth == found[y].depth && found[x].parent != found[y].parent
}
