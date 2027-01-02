package leetcode

// LeetCode #1334 - Find the City With the Smallest Number of Neighbors at a Threshold Distance
//
// All-pairs shortest paths count the cities within the threshold, and a tie keeps the larger city number.
func findTheCity(n int, edges [][]int, distanceThreshold int) int {
	const inf = 1 << 30
	dist := make([][]int, n)
	for i := 0; i < n; i++ {
		dist[i] = make([]int, n)
		for j := 0; j < n; j++ {
			if i == j {
				continue
			}
			dist[i][j] = inf
		}
	}
	for _, edge := range edges {
		dist[edge[0]][edge[1]] = edge[2]
		dist[edge[1]][edge[0]] = edge[2]
	}
	for mid := 0; mid < n; mid++ {
		for from := 0; from < n; from++ {
			for to := 0; to < n; to++ {
				if dist[from][mid]+dist[mid][to] < dist[from][to] {
					dist[from][to] = dist[from][mid] + dist[mid][to]
				}
			}
		}
	}
	bestCity, bestCount := 0, n
	for city := 0; city < n; city++ {
		count := 0
		for other := 0; other < n; other++ {
			if city != other && dist[city][other] <= distanceThreshold {
				count++
			}
		}
		if count <= bestCount {
			bestCount = count
			bestCity = city
		}
	}
	return bestCity
}
