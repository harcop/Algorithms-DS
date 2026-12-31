package leetcode

// LeetCode #1273 - Delete Tree Nodes
//
// Each subtree reports its sum and remaining size, and a zero sum drops that whole subtree.
func deleteTreeNodes(nodes int, parent []int, value []int) int {
	children := make([][]int, nodes)
	for i := 1; i < nodes; i++ {
		children[parent[i]] = append(children[parent[i]], i)
	}
	var walk func(int) (int, int)
	walk = func(node int) (int, int) {
		sum, count := value[node], 1
		for _, child := range children[node] {
			childSum, childCount := walk(child)
			sum += childSum
			count += childCount
		}
		if sum == 0 {
			return 0, 0
		}
		return sum, count
	}
	_, remaining := walk(0)
	return remaining
}
