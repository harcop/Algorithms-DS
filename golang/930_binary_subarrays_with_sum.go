package leetcode

// LeetCode #930 - Binary Subarrays With Sum
//
// A prefix sum remembers how many earlier prefixes leave the wanted sum.
func numSubarraysWithSum(nums []int, goal int) int {
	count := map[int]int{0: 1}
	sum, total := 0, 0
	for _, value := range nums {
		sum += value
		total += count[sum-goal]
		count[sum]++
	}
	return total
}
