package leetcode

// LeetCode #704 - Binary Search
//
// LeetCode names this search; that name already belongs to search in a rotated array (#33).
// The half that still contains the target is the only one that stays.
func binarySearch(nums []int, target int) int {
	lo, hi := 0, len(nums)-1
	for lo <= hi {
		mid := lo + (hi-lo)/2
		if nums[mid] == target {
			return mid
		}
		if nums[mid] < target {
			lo = mid + 1
			continue
		}
		hi = mid - 1
	}
	return -1
}
