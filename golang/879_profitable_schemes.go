package leetcode

// LeetCode #879 - Profitable Schemes
//
// Each crime is taken or skipped, and profit above the requirement is folded into one bucket.
func profitableSchemes(n int, minProfit int, group []int, profit []int) int {
	const mod = 1_000_000_007
	ways := make([][]int, n+1)
	for members := range ways {
		ways[members] = make([]int, minProfit+1)
		ways[members][0] = 1
	}
	for crime, members := range group {
		gain := profit[crime]
		for people := n; people >= members; people-- {
			for earned := minProfit; earned >= 0; earned-- {
				next := min(minProfit, earned+gain)
				ways[people][next] = (ways[people][next] + ways[people-members][earned]) % mod
			}
		}
	}
	return ways[n][minProfit]
}
