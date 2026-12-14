package leetcode

// LeetCode #935 - Knight Dialer
//
// Each hop lands on the digits a knight can reach, and the counts are folded forward one step at a time.
func knightDialer(n int) int {
	const mod = 1_000_000_007
	hops := [10][]int{
		{4, 6},
		{6, 8},
		{7, 9},
		{4, 8},
		{0, 3, 9},
		{},
		{0, 1, 7},
		{2, 6},
		{1, 3},
		{2, 4},
	}
	ways := [10]int{}
	for digit := range ways {
		ways[digit] = 1
	}
	for step := 1; step < n; step++ {
		next := [10]int{}
		for digit := 0; digit < 10; digit++ {
			for _, to := range hops[digit] {
				next[to] = (next[to] + ways[digit]) % mod
			}
		}
		ways = next
	}
	total := 0
	for _, count := range ways {
		total = (total + count) % mod
	}
	return total
}
