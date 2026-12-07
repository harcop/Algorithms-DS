package leetcode

// LeetCode #839 - Similar String Groups
//
// Strings that differ by one swap belong to the same group, and the answer is the number of groups.
func numSimilarGroups(strs []string) int {
	n := len(strs)
	parent := make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}
	union := func(a, b int) {
		ra, rb := find(a), find(b)
		if ra != rb {
			parent[ra] = rb
		}
	}
	for i := 0; i < n; i++ {
		for j := i + 1; j < n; j++ {
			if oneSwapApart(strs[i], strs[j]) {
				union(i, j)
			}
		}
	}
	groups := 0
	for i := range parent {
		if find(i) == i {
			groups++
		}
	}
	return groups
}

func oneSwapApart(a, b string) bool {
	first, second := -1, -1
	for i := range a {
		if a[i] == b[i] {
			continue
		}
		if first < 0 {
			first = i
			continue
		}
		if second >= 0 {
			return false
		}
		second = i
	}
	if first < 0 {
		return true
	}
	return second >= 0 && a[first] == b[second] && a[second] == b[first]
}
