package leetcode

// LeetCode #1319 - Number of Operations to Make Network Connected
//
// Spare cables can join remaining components only when the network already has at least n-1 cables.
func makeConnected(n int, connections [][]int) int {
	if len(connections) < n-1 {
		return -1
	}
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(i int) int {
		if parent[i] != i {
			parent[i] = find(parent[i])
		}
		return parent[i]
	}
	components := n
	for _, connection := range connections {
		left, right := find(connection[0]), find(connection[1])
		if left == right {
			continue
		}
		parent[left] = right
		components--
	}
	return components - 1
}
