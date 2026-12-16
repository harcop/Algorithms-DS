package leetcode

// LeetCode #968 - Binary Tree Cameras
//
// A node places a camera only when a child still needs coverage, and the root does so if it is left uncovered.
func minCameraCover(root *TreeNode) int {
	const (
		needsCover = 0
		hasCamera  = 1
		covered    = 2
	)
	cameras := 0
	var cover func(*TreeNode) int
	cover = func(node *TreeNode) int {
		if node == nil {
			return covered
		}
		left, right := cover(node.Left), cover(node.Right)
		if left == needsCover || right == needsCover {
			cameras++
			return hasCamera
		}
		if left == hasCamera || right == hasCamera {
			return covered
		}
		return needsCover
	}
	if cover(root) == needsCover {
		cameras++
	}
	return cameras
}
