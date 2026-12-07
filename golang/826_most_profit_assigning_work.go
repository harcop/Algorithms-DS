package leetcode

import "sort"

// LeetCode #826 - Most Profit Assigning Work
//
// Jobs are ordered by difficulty, and each worker takes the best profit among the jobs they can finish.
func maxProfitAssignment(difficulty []int, profit []int, worker []int) int {
	jobs := make([][2]int, len(difficulty))
	for i := range difficulty {
		jobs[i] = [2]int{difficulty[i], profit[i]}
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i][0] < jobs[j][0] })
	best := 0
	for i := range jobs {
		best = max(best, jobs[i][1])
		jobs[i][1] = best
	}
	total := 0
	for _, ability := range worker {
		lo, hi := 0, len(jobs)
		for lo < hi {
			mid := (lo + hi) / 2
			if jobs[mid][0] <= ability {
				lo = mid + 1
				continue
			}
			hi = mid
		}
		if lo > 0 {
			total += jobs[lo-1][1]
		}
	}
	return total
}
