package leetcode

// LeetCode #1335 - Minimum Difficulty of a Job Schedule
//
// Each day takes a suffix of the remaining jobs, and that day's cost is the hardest job in the chosen block.
func minDifficulty(jobDifficulty []int, d int) int {
	n := len(jobDifficulty)
	if n < d {
		return -1
	}
	const inf = 1 << 30
	dp := make([][]int, d+1)
	for day := range dp {
		dp[day] = make([]int, n+1)
		for i := range dp[day] {
			dp[day][i] = inf
		}
	}
	dp[0][0] = 0
	for day := 1; day <= d; day++ {
		for finish := day; finish <= n; finish++ {
			hardest := 0
			for start := finish; start >= day; start-- {
				hardest = max(hardest, jobDifficulty[start-1])
				if dp[day-1][start-1] == inf {
					continue
				}
				dp[day][finish] = min(dp[day][finish], dp[day-1][start-1]+hardest)
			}
		}
	}
	return dp[d][n]
}
