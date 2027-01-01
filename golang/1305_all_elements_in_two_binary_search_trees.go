package leetcode

// LeetCode #1305 - All Elements in Two Binary Search Trees
//
// Each tree is read in order, and the two sorted lists are merged into one ascending list.
func getAllElements(root1 *TreeNode, root2 *TreeNode) []int {
	left := bstInorderValues(root1)
	right := bstInorderValues(root2)
	answer := make([]int, 0, len(left)+len(right))
	i, j := 0, 0
	for i < len(left) && j < len(right) {
		if left[i] < right[j] {
			answer = append(answer, left[i])
			i++
			continue
		}
		answer = append(answer, right[j])
		j++
	}
	answer = append(answer, left[i:]...)
	answer = append(answer, right[j:]...)
	return answer
}

func bstInorderValues(root *TreeNode) []int {
	values := []int{}
	var walk func(*TreeNode)
	walk = func(node *TreeNode) {
		if node == nil {
			return
		}
		walk(node.Left)
		values = append(values, node.Val)
		walk(node.Right)
	}
	walk(root)
	return values
}
