package leetcode

// LeetCode #959 - Regions Cut By Slashes
//
// Each cell is four triangles, a slash joins two pairs of them, and shared edges join neighboring cells.
func regionsBySlashes(grid []string) int {
	n := len(grid)
	parent := make([]int, 4*n*n)
	for i := range parent {
		parent[i] = i
	}
	find := func(node int) int {
		for parent[node] != node {
			parent[node] = parent[parent[node]]
			node = parent[node]
		}
		return node
	}
	union := func(a, b int) {
		pa, pb := find(a), find(b)
		if pa != pb {
			parent[pa] = pb
		}
	}
	triangle := func(row, col, part int) int {
		return (row*n+col)*4 + part
	}
	for row := 0; row < n; row++ {
		for col := 0; col < n; col++ {
			base := triangle(row, col, 0)
			switch grid[row][col] {
			case ' ':
				union(base, base+1)
				union(base+1, base+2)
				union(base+2, base+3)
			case '/':
				union(base, base+3)
				union(base+1, base+2)
			default:
				union(base, base+1)
				union(base+2, base+3)
			}
			if row+1 < n {
				union(triangle(row, col, 2), triangle(row+1, col, 0))
			}
			if col+1 < n {
				union(triangle(row, col, 1), triangle(row, col+1, 3))
			}
		}
	}
	regions := 0
	for node := range parent {
		if find(node) == node {
			regions++
		}
	}
	return regions
}
