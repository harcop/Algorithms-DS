package leetcode

// LeetCode #815 - Bus Routes
//
// Boarding a bus reaches every stop on its route, and a breadth-first search counts the buses.
func numBusesToDestination(routes [][]int, source int, target int) int {
	if source == target {
		return 0
	}
	stopRoutes := map[int][]int{}
	for bus, route := range routes {
		for _, stop := range route {
			stopRoutes[stop] = append(stopRoutes[stop], bus)
		}
	}
	queue := []int{source}
	seenStop := map[int]bool{source: true}
	seenBus := make([]bool, len(routes))
	buses := 0
	for len(queue) > 0 {
		buses++
		next := []int{}
		for _, stop := range queue {
			for _, bus := range stopRoutes[stop] {
				if seenBus[bus] {
					continue
				}
				seenBus[bus] = true
				for _, stop := range routes[bus] {
					if seenStop[stop] {
						continue
					}
					if stop == target {
						return buses
					}
					seenStop[stop] = true
					next = append(next, stop)
				}
			}
		}
		queue = next
	}
	return -1
}
