package leetcode

// LeetCode #1287 - Element Appearing More Than 25% In Sorted Array
//
// A value that covers more than a quarter of the array must match the entry a quarter of the length ahead.
func findSpecialInteger(arr []int) int {
	span := len(arr) / 4
	for i := 0; i+span < len(arr); i++ {
		if arr[i] == arr[i+span] {
			return arr[i]
		}
	}
	return arr[0]
}
