package leetcode

// LeetCode #1064 - Fixed Point
//
// The values rise faster than the indices, so the first place where the value is at least the index is binary searched.
func fixedPoint(arr []int) int {
	left, right := 0, len(arr)-1
	for left < right {
		mid := (left + right) / 2
		if arr[mid] >= mid {
			right = mid
			continue
		}
		left = mid + 1
	}
	if arr[left] == left {
		return left
	}
	return -1
}
