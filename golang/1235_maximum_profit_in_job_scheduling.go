package leetcode

import "sort"

// LeetCode #1235 - Maximum Profit in Job Scheduling
//
// Jobs are taken in ending order, and each job adds its profit to the best schedule that finished by its start.
func jobScheduling(startTime []int, endTime []int, profit []int) int {
	n := len(startTime)
	jobs := make([][3]int, n)
	for i := 0; i < n; i++ {
		jobs[i] = [3]int{startTime[i], endTime[i], profit[i]}
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i][1] < jobs[j][1] })
	dp := make([]int, n+1)
	for i := 1; i <= n; i++ {
		start := jobs[i-1][0]
		previous := sort.Search(i-1, func(j int) bool { return jobs[j][1] > start })
		dp[i] = max(dp[i-1], dp[previous]+jobs[i-1][2])
	}
	return dp[n]
}
