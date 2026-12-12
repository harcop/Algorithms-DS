package leetcode

// LeetCode #919 - Complete Binary Tree Inserter
//
// Level order keeps the parent of the next node at index (size-1)/2.
type CBTInserter struct {
	root  *TreeNode
	order []*TreeNode
}

func NewCBTInserter(root *TreeNode) CBTInserter {
	order := []*TreeNode{}
	queue := []*TreeNode{root}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		order = append(order, node)
		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		if node.Right != nil {
			queue = append(queue, node.Right)
		}
	}
	return CBTInserter{root: root, order: order}
}

func (tree *CBTInserter) Insert(val int) int {
	node := &TreeNode{Val: val}
	parent := tree.order[(len(tree.order)-1)/2]
	if parent.Left == nil {
		parent.Left = node
	} else {
		parent.Right = node
	}
	tree.order = append(tree.order, node)
	return parent.Val
}

func (tree *CBTInserter) GetRoot() *TreeNode {
	return tree.root
}
