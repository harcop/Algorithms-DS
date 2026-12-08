package leetcode

// LeetCode #852 - Peak Index in a Mountain Array
//
// The search moves toward the side that is still climbing.
func peakIndexInMountainArray(arr []int) int {
	left, right := 0, len(arr)-1
	for left < right {
		mid := (left + right) / 2
		if arr[mid] < arr[mid+1] {
			left = mid + 1
		} else {
			right = mid
		}
	}
	return left
}
