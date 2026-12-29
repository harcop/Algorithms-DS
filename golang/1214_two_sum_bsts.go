package leetcode

// LeetCode #1214 - Two Sum BSTs
//
// Every value of the first tree is paired with a search for the remaining amount in the second tree.
func twoSumBSTs(root1 *TreeNode, root2 *TreeNode, target int) bool {
	if root1 == nil {
		return false
	}
	return bstContains(root2, target-root1.Val) ||
		twoSumBSTs(root1.Left, root2, target) ||
		twoSumBSTs(root1.Right, root2, target)
}

func bstContains(node *TreeNode, value int) bool {
	for node != nil {
		if node.Val == value {
			return true
		}
		if value < node.Val {
			node = node.Left
			continue
		}
		node = node.Right
	}
	return false
}
