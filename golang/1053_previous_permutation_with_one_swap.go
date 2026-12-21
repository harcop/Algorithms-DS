package leetcode

// LeetCode #1053 - Previous Permutation With One Swap
//
// The rightmost descent is lowered by swapping it with the largest smaller value to its right, using the leftmost copy of that value.
func prevPermOpt1(arr []int) []int {
	i := len(arr) - 2
	for i >= 0 && arr[i] <= arr[i+1] {
		i--
	}
	if i < 0 {
		return arr
	}
	j := len(arr) - 1
	for arr[j] >= arr[i] || arr[j] == arr[j-1] {
		j--
	}
	arr[i], arr[j] = arr[j], arr[i]
	return arr
}
