package leetcode

// LeetCode #1191 - K-Concatenation Maximum Sum
//
// The best sum inside one copy is compared with a suffix joined to a prefix, plus any positive full copies between them.
func kConcatenationMaxSum(arr []int, k int) int {
	const mod = 1_000_000_007
	best, running, total, prefix := 0, 0, 0, 0
	for _, value := range arr {
		running = max(0, running+value)
		best = max(best, running)
		total += value
		prefix = max(prefix, total)
	}
	if k == 1 {
		return best % mod
	}
	suffix, tail := 0, 0
	for i := len(arr) - 1; i >= 0; i-- {
		tail += arr[i]
		suffix = max(suffix, tail)
	}
	bridge := suffix + prefix + max(0, total)*(k-2)
	return max(best, bridge) % mod
}
