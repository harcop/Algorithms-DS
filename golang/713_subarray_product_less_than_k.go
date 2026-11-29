package leetcode

// LeetCode #713 - Subarray Product Less Than K
//
// The window grows on the right and shrinks from the left until the product drops below k.
func numSubarrayProductLessThanK(nums []int, k int) int {
	if k <= 0 {
		return 0
	}
	product, left, count := 1, 0, 0
	lastZero := -1
	for right, num := range nums {
		if num == 0 {
			lastZero = right
			product = 1
			left = right + 1
			count += right + 1
			continue
		}
		product *= num
		for product >= k && left <= right {
			product /= nums[left]
			left++
		}
		count += right - left + 1
		if lastZero >= 0 {
			count += lastZero + 1
		}
	}
	return count
}
