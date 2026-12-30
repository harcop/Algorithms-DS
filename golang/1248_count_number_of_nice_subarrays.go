package leetcode

// LeetCode #1248 - Count Number of Nice Subarrays
//
// Each prefix records how many odds it has seen, and a nice subarray ends where that count is exactly k above an earlier prefix.
func numberOfSubarrays(nums []int, k int) int {
	count := map[int]int{0: 1}
	odds, answer := 0, 0
	for _, value := range nums {
		odds += value % 2
		answer += count[odds-k]
		count[odds]++
	}
	return answer
}
