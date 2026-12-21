package leetcode

import "sort"

// LeetCode #1057 - Campus Bikes
//
// Every worker and bike pair is ordered by distance, then worker, then bike, and the first free pair is assigned.
func assignBikes(workers [][]int, bikes [][]int) []int {
	type pair struct {
		distance int
		worker   int
		bike     int
	}
	pairs := make([]pair, 0, len(workers)*len(bikes))
	for i, worker := range workers {
		for j, bike := range bikes {
			distance := absInt(worker[0]-bike[0]) + absInt(worker[1]-bike[1])
			pairs = append(pairs, pair{distance, i, j})
		}
	}
	sort.Slice(pairs, func(i, j int) bool {
		if pairs[i].distance != pairs[j].distance {
			return pairs[i].distance < pairs[j].distance
		}
		if pairs[i].worker != pairs[j].worker {
			return pairs[i].worker < pairs[j].worker
		}
		return pairs[i].bike < pairs[j].bike
	})
	assigned := make([]int, len(workers))
	for i := range assigned {
		assigned[i] = -1
	}
	used := make([]bool, len(bikes))
	taken := 0
	for _, choice := range pairs {
		if assigned[choice.worker] != -1 || used[choice.bike] {
			continue
		}
		assigned[choice.worker] = choice.bike
		used[choice.bike] = true
		taken++
		if taken == len(workers) {
			break
		}
	}
	return assigned
}
