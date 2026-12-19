package leetcode

// LeetCode #1010 - Pairs of Songs With Total Durations Divisible by 60
//
// A song pairs with every earlier song whose remainder completes a multiple of 60.
func numPairsDivisibleBy60(time []int) int {
	count := [60]int{}
	pairs := 0
	for _, duration := range time {
		remainder := duration % 60
		pairs += count[(60-remainder)%60]
		count[remainder]++
	}
	return pairs
}
