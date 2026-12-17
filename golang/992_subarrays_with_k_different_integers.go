package leetcode

// LeetCode #992 - Subarrays with K Different Integers
//
// Subarrays with exactly k distinct values are those with at most k, minus those with at most k - 1.
func subarraysWithKDistinct(nums []int, k int) int {
	return subarraysWithAtMostDistinct(nums, k) - subarraysWithAtMostDistinct(nums, k-1)
}

func subarraysWithAtMostDistinct(nums []int, k int) int {
	if k <= 0 {
		return 0
	}
	count := map[int]int{}
	left, total := 0, 0
	for right, value := range nums {
		if count[value] == 0 {
			k--
		}
		count[value]++
		for k < 0 {
			count[nums[left]]--
			if count[nums[left]] == 0 {
				k++
			}
			left++
		}
		total += right - left + 1
	}
	return total
}
