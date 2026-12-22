package leetcode

import "math/bits"

// LeetCode #1066 - Campus Bikes II
//
// Each mask of used bikes assigns the next worker, and the cheapest way to finish every worker is kept.
func assignBikesII(workers [][]int, bikes [][]int) int {
	workersCount, bikesCount := len(workers), len(bikes)
	limit := 1 << bikesCount
	best := make([]int, limit)
	for mask := 1; mask < limit; mask++ {
		best[mask] = 1 << 30
	}
	for mask := 0; mask < limit; mask++ {
		worker := bits.OnesCount(uint(mask))
		if worker >= workersCount {
			continue
		}
		for bike := 0; bike < bikesCount; bike++ {
			if mask&(1<<bike) != 0 {
				continue
			}
			distance := absInt(workers[worker][0]-bikes[bike][0]) + absInt(workers[worker][1]-bikes[bike][1])
			next := mask | (1 << bike)
			best[next] = min(best[next], best[mask]+distance)
		}
	}
	answer := 1 << 30
	for mask := 0; mask < limit; mask++ {
		if bits.OnesCount(uint(mask)) == workersCount {
			answer = min(answer, best[mask])
		}
	}
	return answer
}
