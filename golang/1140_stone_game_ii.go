package leetcode

// LeetCode #1140 - Stone Game II
//
// The current player takes a suffix total minus the opponent's best reply, trying every allowed pile count from the remaining start.
func stoneGameII(piles []int) int {
	n := len(piles)
	prefix := make([]int, n+1)
	memo := make([][]int, n)
	for i, stones := range piles {
		prefix[i+1] = prefix[i] + stones
		memo[i] = make([]int, n+1)
	}
	var best func(int, int) int
	best = func(start int, m int) int {
		if m*2 >= n-start {
			return prefix[n] - prefix[start]
		}
		if memo[start][m] > 0 {
			return memo[start][m]
		}
		answer := 0
		for take := 1; take <= m*2; take++ {
			nextM := m
			if take > nextM {
				nextM = take
			}
			candidate := prefix[n] - prefix[start] - best(start+take, nextM)
			if candidate > answer {
				answer = candidate
			}
		}
		memo[start][m] = answer
		return answer
	}
	return best(0, 1)
}
