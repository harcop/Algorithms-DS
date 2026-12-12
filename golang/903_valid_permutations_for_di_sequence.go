package leetcode

// LeetCode #903 - Valid Permutations for DI Sequence
//
// The state is the rank of the latest value, and I or D selects which earlier ranks can precede it.
func numPermsDISequence(s string) int {
	const mod = 1_000_000_007
	n := len(s)
	dp := make([]int, n+1)
	dp[0] = 1
	for i := 1; i <= n; i++ {
		next := make([]int, n+1)
		if s[i-1] == 'I' {
			for j := 0; j <= i; j++ {
				for k := 0; k < j && k < i; k++ {
					next[j] = (next[j] + dp[k]) % mod
				}
			}
		} else {
			for j := 0; j <= i; j++ {
				for k := j; k < i; k++ {
					next[j] = (next[j] + dp[k]) % mod
				}
			}
		}
		dp = next
	}
	total := 0
	for _, ways := range dp {
		total = (total + ways) % mod
	}
	return total
}
