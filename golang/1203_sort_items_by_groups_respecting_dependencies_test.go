package leetcode

import "testing"

func validItemOrder(order []int, n int, group []int, beforeItems [][]int) bool {
	if len(order) != n {
		return false
	}
	position := make([]int, n)
	for i, item := range order {
		position[item] = i
	}
	for item, before := range beforeItems {
		for _, previous := range before {
			if position[previous] >= position[item] {
				return false
			}
		}
	}
	closed := map[int]bool{}
	for i := 1; i < n; i++ {
		if group[order[i]] == group[order[i-1]] {
			continue
		}
		if group[order[i-1]] != -1 {
			closed[group[order[i-1]]] = true
		}
		if closed[group[order[i]]] {
			return false
		}
	}
	return true
}

func TestSortItemsExamples(t *testing.T) {
	group := []int{-1, -1, 1, 0, 0, 1, 0, -1}
	before := [][]int{{}, {6}, {5}, {6}, {3, 6}, {}, {}, {}}
	got := sortItems(8, 2, group, before)
	if !validItemOrder(got, 8, group, before) {
		t.Fatalf("sortItems() = %v, which is not a valid order", got)
	}
	before = [][]int{{}, {6}, {5}, {6}, {3}, {}, {4}, {}}
	if got := sortItems(8, 2, group, before); len(got) != 0 {
		t.Fatalf("sortItems() = %v, want none", got)
	}
}
