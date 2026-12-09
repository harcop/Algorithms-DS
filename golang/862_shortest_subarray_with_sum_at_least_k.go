package leetcode

// LeetCode #862 - Shortest Subarray with Sum at Least K
//
// Prefix sums stay increasing in a deque, and the front is the closest start that already reaches k.
func shortestSubarray(nums []int, k int) int {
	prefix := make([]int, len(nums)+1)
	for i, value := range nums {
		prefix[i+1] = prefix[i] + value
	}
	best := len(nums) + 1
	deque := make([]int, 0, len(prefix))
	for i, sum := range prefix {
		for len(deque) > 0 && sum-prefix[deque[0]] >= k {
			best = min(best, i-deque[0])
			deque = deque[1:]
		}
		for len(deque) > 0 && prefix[deque[len(deque)-1]] >= sum {
			deque = deque[:len(deque)-1]
		}
		deque = append(deque, i)
	}
	if best > len(nums) {
		return -1
	}
	return best
}
