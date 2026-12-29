package leetcode

// LeetCode #1203 - Sort Items by Groups Respecting Dependencies
//
// Groups are ordered by their cross-group dependencies, and each group's items are ordered before the groups are joined.
func sortItems(n int, m int, group []int, beforeItems [][]int) []int {
	groups := append([]int(nil), group...)
	groupCount := m
	for i, g := range groups {
		if g == -1 {
			groups[i] = groupCount
			groupCount++
		}
	}
	itemGraph := make([][]int, n)
	itemDegree := make([]int, n)
	groupGraph := make([][]int, groupCount)
	groupDegree := make([]int, groupCount)
	for item, before := range beforeItems {
		for _, previous := range before {
			itemGraph[previous] = append(itemGraph[previous], item)
			itemDegree[item]++
			if groups[previous] != groups[item] {
				groupGraph[groups[previous]] = append(groupGraph[groups[previous]], groups[item])
				groupDegree[groups[item]]++
			}
		}
	}
	itemOrder := topologicalOrder(itemGraph, itemDegree)
	groupOrder := topologicalOrder(groupGraph, groupDegree)
	if itemOrder == nil || groupOrder == nil {
		return []int{}
	}
	byGroup := make([][]int, groupCount)
	for _, item := range itemOrder {
		byGroup[groups[item]] = append(byGroup[groups[item]], item)
	}
	answer := make([]int, 0, n)
	for _, g := range groupOrder {
		answer = append(answer, byGroup[g]...)
	}
	return answer
}

func topologicalOrder(graph [][]int, degree []int) []int {
	queue := []int{}
	for node, d := range degree {
		if d == 0 {
			queue = append(queue, node)
		}
	}
	order := make([]int, 0, len(graph))
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		order = append(order, node)
		for _, next := range graph[node] {
			degree[next]--
			if degree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(order) != len(graph) {
		return nil
	}
	return order
}
