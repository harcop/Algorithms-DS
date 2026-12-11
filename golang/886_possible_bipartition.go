package leetcode

// LeetCode #886 - Possible Bipartition
//
// People who dislike each other must take opposite colors, so the dislike graph has to be bipartite.
func possibleBipartition(n int, dislikes [][]int) bool {
	graph := make([][]int, n+1)
	for _, pair := range dislikes {
		graph[pair[0]] = append(graph[pair[0]], pair[1])
		graph[pair[1]] = append(graph[pair[1]], pair[0])
	}
	color := make([]int, n+1)
	var paint func(int, int) bool
	paint = func(person, side int) bool {
		if color[person] != 0 {
			return color[person] == side
		}
		color[person] = side
		for _, other := range graph[person] {
			if !paint(other, -side) {
				return false
			}
		}
		return true
	}
	for person := 1; person <= n; person++ {
		if color[person] == 0 && !paint(person, 1) {
			return false
		}
	}
	return true
}
