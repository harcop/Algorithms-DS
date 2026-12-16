package leetcode

// LeetCode #974 - Subarray Sums Divisible by K
//
// Two prefixes with the same remainder differ by a multiple of k.
func subarraysDivByK(nums []int, k int) int {
	count := map[int]int{0: 1}
	sum, total := 0, 0
	for _, value := range nums {
		sum = ((sum+value)%k + k) % k
		total += count[sum]
		count[sum]++
	}
	return total
}
