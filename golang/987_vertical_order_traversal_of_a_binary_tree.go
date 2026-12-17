package leetcode

import "sort"

// LeetCode #987 - Vertical Order Traversal of a Binary Tree
//
// Nodes are grouped by column after they are ordered by column, then row, then value.
func verticalTraversal(root *TreeNode) [][]int {
	type placed struct {
		row int
		col int
		val int
	}
	var nodes []placed
	var walk func(*TreeNode, int, int)
	walk = func(node *TreeNode, row, col int) {
		if node == nil {
			return
		}
		nodes = append(nodes, placed{row: row, col: col, val: node.Val})
		walk(node.Left, row+1, col-1)
		walk(node.Right, row+1, col+1)
	}
	walk(root, 0, 0)
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].col != nodes[j].col {
			return nodes[i].col < nodes[j].col
		}
		if nodes[i].row != nodes[j].row {
			return nodes[i].row < nodes[j].row
		}
		return nodes[i].val < nodes[j].val
	})
	columns := [][]int{}
	for i, node := range nodes {
		if i == 0 || node.col != nodes[i-1].col {
			columns = append(columns, []int{node.val})
			continue
		}
		columns[len(columns)-1] = append(columns[len(columns)-1], node.val)
	}
	return columns
}
