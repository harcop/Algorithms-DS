package leetcode

// LeetCode #894 - All Possible Full Binary Trees
//
// A full tree puts an odd number of nodes on the left and the rest on the right, and both shapes are reused.
func allPossibleFBT(n int) []*TreeNode {
	if n%2 == 0 {
		return nil
	}
	memo := map[int][]*TreeNode{}
	var build func(int) []*TreeNode
	build = func(nodes int) []*TreeNode {
		if trees, ok := memo[nodes]; ok {
			return trees
		}
		if nodes == 1 {
			memo[1] = []*TreeNode{{}}
			return memo[1]
		}
		var trees []*TreeNode
		for leftNodes := 1; leftNodes < nodes; leftNodes += 2 {
			for _, left := range build(leftNodes) {
				for _, right := range build(nodes - 1 - leftNodes) {
					trees = append(trees, &TreeNode{Left: left, Right: right})
				}
			}
		}
		memo[nodes] = trees
		return trees
	}
	return build(n)
}
