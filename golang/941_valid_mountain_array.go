package leetcode

// LeetCode #941 - Valid Mountain Array
//
// The values must climb strictly and then fall strictly, with both sides present.
func validMountainArray(arr []int) bool {
	n := len(arr)
	if n < 3 {
		return false
	}
	peak := 0
	for peak+1 < n && arr[peak] < arr[peak+1] {
		peak++
	}
	if peak == 0 || peak == n-1 {
		return false
	}
	for peak+1 < n && arr[peak] > arr[peak+1] {
		peak++
	}
	return peak == n-1
}
