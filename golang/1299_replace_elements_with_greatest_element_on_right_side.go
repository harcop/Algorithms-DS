package leetcode

// LeetCode #1299 - Replace Elements with Greatest Element on Right Side
//
// The walk moves from the right, writing the greatest value seen so far and then updating that greatest value.
func replaceElements(arr []int) []int {
	greatest := -1
	for i := len(arr) - 1; i >= 0; i-- {
		arr[i], greatest = greatest, max(arr[i], greatest)
	}
	return arr
}
