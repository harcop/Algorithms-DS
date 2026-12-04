package leetcode

// LeetCode #787 - Cheapest Flights Within K Stops
//
// Each allowed stop relaxes every flight once, using only prices from the previous round.
func findCheapestPrice(n int, flights [][]int, src int, dst int, k int) int {
	const far = 1 << 30
	dist := make([]int, n)
	for i := range dist {
		dist[i] = far
	}
	dist[src] = 0
	for stop := 0; stop <= k; stop++ {
		next := append([]int(nil), dist...)
		for _, flight := range flights {
			from, to, price := flight[0], flight[1], flight[2]
			if dist[from] == far {
				continue
			}
			if dist[from]+price < next[to] {
				next[to] = dist[from] + price
			}
		}
		dist = next
	}
	if dist[dst] == far {
		return -1
	}
	return dist[dst]
}
