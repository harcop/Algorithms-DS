package leetcode

// LeetCode #774 - Minimize Max Distance to Gas Station
//
// Binary search the gap, and each existing stretch says how many stations it needs to stay inside that gap.
func minmaxGasDist(stations []int, k int) float64 {
	lo, hi := 0.0, float64(stations[len(stations)-1]-stations[0])
	for step := 0; step < 80; step++ {
		mid := (lo + hi) / 2
		if gasStationsNeeded(stations, mid) <= k {
			hi = mid
			continue
		}
		lo = mid
	}
	return hi
}

func gasStationsNeeded(stations []int, dist float64) int {
	need := 0
	for i := 1; i < len(stations); i++ {
		gap := float64(stations[i] - stations[i-1])
		need += int((gap - 1e-9) / dist)
	}
	return need
}
