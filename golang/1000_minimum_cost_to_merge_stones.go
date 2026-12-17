package leetcode

// LeetCode #1000 - Minimum Cost to Merge Stones
//
// Each merge of k consecutive piles costs their sum, and a span is paid for only when those merges can finish it.
func mergeStones(stones []int, k int) int {
	n := len(stones)
	if (n-1)%(k-1) != 0 {
		return -1
	}
	prefix := make([]int, n+1)
	for i, pile := range stones {
		prefix[i+1] = prefix[i] + pile
	}
	const unfinished = int(1 << 30)
	cost := make([][]int, n)
	for i := range cost {
		cost[i] = make([]int, n)
	}
	for length := k; length <= n; length++ {
		for start := 0; start+length <= n; start++ {
			end := start + length - 1
			cost[start][end] = unfinished
			for mid := start; mid < end; mid += k - 1 {
				cost[start][end] = min(cost[start][end], cost[start][mid]+cost[mid+1][end])
			}
			if (end-start)%(k-1) == 0 {
				cost[start][end] += prefix[end+1] - prefix[start]
			}
		}
	}
	return cost[0][n-1]
}
