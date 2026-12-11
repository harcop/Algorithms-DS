package leetcode

// LeetCode #889 - Construct Binary Tree from Preorder and Postorder Traversal
//
// The next preorder value is the left root, and its place in postorder gives the size of that subtree.
func constructFromPrePost(preorder []int, postorder []int) *TreeNode {
	postAt := make(map[int]int, len(postorder))
	for i, value := range postorder {
		postAt[value] = i
	}
	var build func(preLeft, preRight, postLeft int) *TreeNode
	build = func(preLeft, preRight, postLeft int) *TreeNode {
		if preLeft > preRight {
			return nil
		}
		root := &TreeNode{Val: preorder[preLeft]}
		if preLeft == preRight {
			return root
		}
		leftSize := postAt[preorder[preLeft+1]] - postLeft + 1
		root.Left = build(preLeft+1, preLeft+leftSize, postLeft)
		root.Right = build(preLeft+leftSize+1, preRight, postLeft+leftSize)
		return root
	}
	return build(0, len(preorder)-1, 0)
}
