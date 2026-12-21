package leetcode

// LeetCode #1042 - Flower Planting With No Adjacent
//
// Each garden takes the smallest flower color that none of its neighbors already use.
func gardenNoAdj(n int, paths [][]int) []int {
	neighbors := make([][]int, n)
	for _, path := range paths {
		neighbors[path[0]-1] = append(neighbors[path[0]-1], path[1]-1)
		neighbors[path[1]-1] = append(neighbors[path[1]-1], path[0]-1)
	}
	flowers := make([]int, n)
	for garden := 0; garden < n; garden++ {
		used := [5]bool{}
		for _, neighbor := range neighbors[garden] {
			used[flowers[neighbor]] = true
		}
		for color := 1; color <= 4; color++ {
			if !used[color] {
				flowers[garden] = color
				break
			}
		}
	}
	return flowers
}
