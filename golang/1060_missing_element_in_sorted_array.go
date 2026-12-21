package leetcode

// LeetCode #1060 - Missing Element in Sorted Array
//
// The count of missing numbers up to each index is binary searched, and the kth gap is measured from the previous present number.
func missingElement(nums []int, k int) int {
	missing := func(index int) int {
		return nums[index] - nums[0] - index
	}
	last := len(nums) - 1
	if missing(last) < k {
		return nums[last] + k - missing(last)
	}
	left, right := 0, last
	for left < right {
		mid := (left + right) / 2
		if missing(mid) < k {
			left = mid + 1
			continue
		}
		right = mid
	}
	return nums[left-1] + k - missing(left-1)
}
