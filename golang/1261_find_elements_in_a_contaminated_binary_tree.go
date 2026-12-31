package leetcode

// LeetCode #1261 - Find Elements in a Contaminated Binary Tree
//
// The tree is restored from the root value 0, and every recovered value is stored for later lookups.
type FindElements struct {
	values map[int]bool
}

func NewFindElements(root *TreeNode) *FindElements {
	found := &FindElements{values: map[int]bool{}}
	var recoverTree func(*TreeNode, int)
	recoverTree = func(node *TreeNode, value int) {
		if node == nil {
			return
		}
		node.Val = value
		found.values[value] = true
		recoverTree(node.Left, 2*value+1)
		recoverTree(node.Right, 2*value+2)
	}
	recoverTree(root, 0)
	return found
}

func (f *FindElements) Find(target int) bool {
	return f.values[target]
}
